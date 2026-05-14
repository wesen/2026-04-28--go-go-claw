package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

type createDashboardSessionRequest struct {
	RunID          string `json:"run_id"`
	InputDBPath    string `json:"input_db_path"`
	OutputDBPath   string `json:"output_db_path"`
	AgentImage     string `json:"agent_image"`
	Prompt         string `json:"prompt"`
	SessionPath    string `json:"session_path"`
	PiHomePath     string `json:"pi_home_path"`
	PiHomeReadOnly bool   `json:"pi_home_read_only"`
	NoDocker       bool   `json:"no_docker"`
	PiMode         string `json:"pi_mode"`
}

type dashboardSessionResponse struct {
	SessionID string `json:"sessionId"`
	RunID     string `json:"runId"`
	Accepted  bool   `json:"accepted"`
	Status    string `json:"status"`
}

type dashboardSnapshotResponse struct {
	SessionID       string                    `json:"sessionId"`
	SnapshotOrdinal string                    `json:"snapshotOrdinal"`
	Status          string                    `json:"status"`
	Entities        []dashboardSnapshotEntity `json:"entities"`
}

type dashboardSnapshotEntity struct {
	Kind             string `json:"kind"`
	ID               string `json:"id"`
	CreatedOrdinal   string `json:"createdOrdinal"`
	LastEventOrdinal string `json:"lastEventOrdinal"`
	Tombstone        bool   `json:"tombstone"`
	Payload          any    `json:"payload"`
}

func (s *Server) createDashboardSession(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.dashboard == nil {
		writeErrText(w, http.StatusServiceUnavailable, "dashboard service not initialized")
		return
	}
	var in createDashboardSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil && err.Error() != "EOF" {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	runID := strings.TrimSpace(in.RunID)
	if runID == "" {
		runID = uuid.NewString()
	}
	cmd := &dashboardv1.StartRunCommand{
		RunId:          runID,
		InputDbPath:    strings.TrimSpace(in.InputDBPath),
		OutputDbPath:   strings.TrimSpace(in.OutputDBPath),
		AgentImage:     strings.TrimSpace(in.AgentImage),
		Prompt:         in.Prompt,
		SessionPath:    strings.TrimSpace(in.SessionPath),
		PiHomePath:     strings.TrimSpace(in.PiHomePath),
		PiHomeReadOnly: in.PiHomeReadOnly,
		NoDocker:       in.NoDocker,
		PiMode:         strings.TrimSpace(in.PiMode),
	}
	if err := s.dashboard.SubmitStartRun(r.Context(), sessionstream.SessionId(runID), cmd); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusAccepted, dashboardSessionResponse{SessionID: runID, RunID: runID, Accepted: true, Status: "starting"})
}

func (s *Server) getDashboardSession(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.dashboard == nil {
		writeErrText(w, http.StatusServiceUnavailable, "dashboard service not initialized")
		return
	}
	sid := sessionstream.SessionId(strings.TrimSpace(r.PathValue("id")))
	if sid == "" {
		writeErrText(w, http.StatusBadRequest, "missing session id")
		return
	}
	snap, err := s.dashboard.Snapshot(r.Context(), sid)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, encodeDashboardSnapshot(snap))
}

func (s *Server) stopDashboardSession(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.dashboard == nil {
		writeErrText(w, http.StatusServiceUnavailable, "dashboard service not initialized")
		return
	}
	runID := strings.TrimSpace(r.PathValue("id"))
	if runID == "" {
		writeErrText(w, http.StatusBadRequest, "missing session id")
		return
	}
	if err := s.dashboard.SubmitStopRun(r.Context(), sessionstream.SessionId(runID), &dashboardv1.StopRunCommand{RunId: runID}); err != nil {
		writeErr(w, http.StatusNotImplemented, err)
		return
	}
	writeJSON(w, http.StatusAccepted, dashboardSessionResponse{SessionID: runID, RunID: runID, Accepted: true, Status: "stop_requested"})
}

func (s *Server) abortDashboardSession(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.dashboard == nil {
		writeErrText(w, http.StatusServiceUnavailable, "dashboard service not initialized")
		return
	}
	runID := strings.TrimSpace(r.PathValue("id"))
	if runID == "" {
		writeErrText(w, http.StatusBadRequest, "missing session id")
		return
	}
	if err := s.dashboard.SubmitAbortRun(r.Context(), sessionstream.SessionId(runID), &dashboardv1.AbortRunCommand{RunId: runID}); err != nil {
		writeErr(w, http.StatusNotImplemented, err)
		return
	}
	writeJSON(w, http.StatusAccepted, dashboardSessionResponse{SessionID: runID, RunID: runID, Accepted: true, Status: "abort_requested"})
}

func (s *Server) dashboardWS(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.dashboard == nil || s.dashboard.WebSocketHandler() == nil {
		writeErrText(w, http.StatusServiceUnavailable, "dashboard websocket transport not initialized")
		return
	}
	s.dashboard.WebSocketHandler().ServeHTTP(w, r)
}

func encodeDashboardSnapshot(snap sessionstream.Snapshot) dashboardSnapshotResponse {
	resp := dashboardSnapshotResponse{
		SessionID:       string(snap.SessionId),
		SnapshotOrdinal: fmt.Sprintf("%d", snap.SnapshotOrdinal),
		Entities:        make([]dashboardSnapshotEntity, 0, len(snap.Entities)),
	}
	for _, entity := range snap.Entities {
		resp.Entities = append(resp.Entities, dashboardSnapshotEntity{
			Kind:             entity.Kind,
			ID:               entity.Id,
			CreatedOrdinal:   fmt.Sprintf("%d", entity.CreatedOrdinal),
			LastEventOrdinal: fmt.Sprintf("%d", entity.LastEventOrdinal),
			Tombstone:        entity.Tombstone,
			Payload:          encodeProtoJSON(entity.Payload),
		})
	}
	resp.Status = dashboardSnapshotStatus(resp.Entities)
	return resp
}

func dashboardSnapshotStatus(entities []dashboardSnapshotEntity) string {
	status := "idle"
	for _, entity := range entities {
		payload, ok := entity.Payload.(map[string]any)
		if !ok {
			continue
		}
		if s, ok := payload["status"].(string); ok && strings.TrimSpace(s) != "" {
			status = s
		}
	}
	return status
}

func encodeProtoJSON(msg proto.Message) any {
	if msg == nil {
		return nil
	}
	body, err := protojson.MarshalOptions{EmitUnpopulated: false, UseProtoNames: false}.Marshal(msg)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	var out any
	if err := json.Unmarshal(body, &out); err != nil {
		return string(body)
	}
	return out
}
