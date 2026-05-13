package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	"github.com/go-go-golems/claw-agent-runtime/internal/presets"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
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
	writeJSON(w, http.StatusOK, presets.PresetListResponse{Presets: m.Catalog.Summaries()})
}

func (s *Server) getPreset(w http.ResponseWriter, r *http.Request) {
	m := s.presetMaterializer()
	preset, err := m.Catalog.Get(strings.TrimSpace(r.PathValue("presetId")))
	if err != nil {
		writePresetErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, presets.PresetDetailResponse{Preset: preset})
}

func (s *Server) previewPreset(w http.ResponseWriter, r *http.Request) {
	m := s.presetMaterializer()
	var req presets.PreviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	result, err := m.Catalog.Preview(r.Context(), strings.TrimSpace(r.PathValue("presetId")), req)
	if err != nil {
		if errors.Is(err, presets.ErrInvalidParams) {
			writeJSON(w, http.StatusBadRequest, result)
			return
		}
		writePresetErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) startPreset(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.dashboard == nil {
		writeErrText(w, http.StatusServiceUnavailable, "dashboard service not initialized")
		return
	}
	m := s.presetMaterializer()
	presetID := strings.TrimSpace(r.PathValue("presetId"))
	var req presets.StartPresetRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	result, err := m.Materialize(r.Context(), presets.MaterializeRequest{RunID: req.RunID, PresetID: presetID, Parameters: req.Parameters})
	if err != nil {
		writePresetErr(w, err)
		return
	}
	runID := result.RunID
	cmd := &dashboardv1.StartRunCommand{
		RunId:          runID,
		InputDbPath:    result.InputDBPath,
		OutputDbPath:   result.OutputDBPath,
		AgentImage:     strings.TrimSpace(req.AgentImage),
		Prompt:         result.Prompt,
		SessionPath:    filepath.Join(filepath.Dir(result.PromptPath), "session.jsonl"),
		PiHomePath:     strings.TrimSpace(req.PiHomePath),
		PiHomeReadOnly: req.PiHomeReadOnly,
		NoDocker:       req.NoDocker,
		PiMode:         strings.TrimSpace(req.PiMode),
	}
	if err := s.dashboard.SubmitStartRun(r.Context(), sessionstream.SessionId(runID), cmd); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, presets.StartPresetRunResponse{
		SessionID: runID,
		RunID:     runID,
		Accepted:  true,
		Status:    "starting",
		Preset:    result.ToSummary(),
	})
}

func writePresetErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, presets.ErrPresetNotFound):
		writeErr(w, http.StatusNotFound, err)
	case errors.Is(err, presets.ErrInvalidParams):
		var validationErr *presets.ParameterValidationError
		if errors.As(err, &validationErr) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "fieldErrors": validationErr.Fields})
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
