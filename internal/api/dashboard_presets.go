package api

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	presetv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/presets/v1"
	"github.com/go-go-golems/claw-agent-runtime/internal/presets"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func (s *Server) presetMaterializer() *presets.Materializer {
	if s != nil && s.materializer != nil {
		return s.materializer
	}
	runsDir := ".claw-runs"
	if s != nil && s.runtime != nil && strings.TrimSpace(s.runtime.RunsDir) != "" {
		runsDir = s.runtime.RunsDir
	}
	return presets.NewMaterializer(runsDir, presets.DefaultCatalog())
}

func (s *Server) listPresets(w http.ResponseWriter, r *http.Request) {
	m := s.presetMaterializer()
	resp, err := presets.PresetListResponseToProto(presets.PresetListResponse{Presets: m.Catalog.Summaries()})
	if err != nil {
		writePresetErr(w, err)
		return
	}
	writeProtoJSON(w, http.StatusOK, resp)
}

func (s *Server) getPreset(w http.ResponseWriter, r *http.Request) {
	m := s.presetMaterializer()
	preset, err := m.Catalog.Get(strings.TrimSpace(r.PathValue("presetId")))
	if err != nil {
		writePresetErr(w, err)
		return
	}
	resp, err := presets.PresetDetailResponseToProto(presets.PresetDetailResponse{Preset: preset})
	if err != nil {
		writePresetErr(w, err)
		return
	}
	writeProtoJSON(w, http.StatusOK, resp)
}

func (s *Server) previewPreset(w http.ResponseWriter, r *http.Request) {
	m := s.presetMaterializer()
	var pbReq presetv1.PreviewRequest
	if err := readProtoJSON(r, &pbReq); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	result, err := m.Catalog.Preview(r.Context(), strings.TrimSpace(r.PathValue("presetId")), presets.PreviewRequestFromProto(&pbReq))
	if err != nil {
		if errors.Is(err, presets.ErrInvalidParams) {
			pbResult, convErr := presets.PreviewResultToProto(result)
			if convErr != nil {
				writePresetErr(w, convErr)
				return
			}
			writeProtoJSON(w, http.StatusBadRequest, pbResult)
			return
		}
		writePresetErr(w, err)
		return
	}
	pbResult, err := presets.PreviewResultToProto(result)
	if err != nil {
		writePresetErr(w, err)
		return
	}
	writeProtoJSON(w, http.StatusOK, pbResult)
}

func (s *Server) startPreset(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.dashboard == nil {
		writeErrText(w, http.StatusServiceUnavailable, "dashboard service not initialized")
		return
	}
	m := s.presetMaterializer()
	presetID := strings.TrimSpace(r.PathValue("presetId"))
	var pbReq presetv1.StartPresetRunRequest
	if err := readProtoJSON(r, &pbReq); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	clientReq := presets.StartPresetRunRequestFromProto(&pbReq)
	result, err := m.Materialize(r.Context(), presets.MaterializeRequest{RunID: clientReq.RunID, PresetID: presetID, Parameters: clientReq.Parameters})
	if err != nil {
		writePresetErr(w, err)
		return
	}
	runID := result.RunID
	cmd := &dashboardv1.StartRunCommand{
		RunId:          runID,
		InputDbPath:    result.InputDBPath,
		OutputDbPath:   result.OutputDBPath,
		AgentImage:     strings.TrimSpace(clientReq.AgentImage),
		Prompt:         result.Prompt,
		SessionPath:    filepath.Join(filepath.Dir(result.PromptPath), "session.jsonl"),
		PiHomePath:     strings.TrimSpace(clientReq.PiHomePath),
		PiHomeReadOnly: clientReq.PiHomeReadOnly,
		NoDocker:       clientReq.NoDocker,
		PiMode:         strings.TrimSpace(clientReq.PiMode),
	}
	if err := s.dashboard.SubmitStartRun(r.Context(), sessionstream.SessionId(runID), cmd); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeProtoJSON(w, http.StatusAccepted, presets.StartPresetRunResponseToProto(presets.StartPresetRunResponse{
		SessionID: runID,
		RunID:     runID,
		Accepted:  true,
		Status:    "starting",
		Preset:    result.ToSummary(),
	}))
}

func readProtoJSON(r *http.Request, msg proto.Message) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	return protojson.UnmarshalOptions{DiscardUnknown: false}.Unmarshal(body, msg)
}

func writeProtoJSON(w http.ResponseWriter, code int, msg proto.Message) {
	body, err := protojson.MarshalOptions{UseProtoNames: false, EmitUnpopulated: false}.Marshal(msg)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(append(body, '\n'))
}

func writePresetErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, presets.ErrPresetNotFound):
		writeErr(w, http.StatusNotFound, err)
	case errors.Is(err, presets.ErrInvalidParams):
		var validationErr *presets.ParameterValidationError
		if errors.As(err, &validationErr) {
			writeProtoJSON(w, http.StatusBadRequest, &presetv1.PresetApiError{SchemaVersion: presets.ProtoSchemaVersion, Error: err.Error(), FieldErrors: presets.FieldErrorsToProto(validationErr.Fields)})
			return
		}
		writeErr(w, http.StatusBadRequest, err)
	case errors.Is(err, presets.ErrUnsafePath):
		writeErr(w, http.StatusBadRequest, err)
	case errors.Is(err, presets.ErrMaterializeExist):
		writeErr(w, http.StatusConflict, err)
	default:
		writeErr(w, http.StatusInternalServerError, err)
	}
}
