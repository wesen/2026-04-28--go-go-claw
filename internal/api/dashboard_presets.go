package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-go-golems/claw-agent-runtime/internal/presets"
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
	writeJSON(w, http.StatusAccepted, presets.StartPresetRunResponse{
		SessionID: "",
		RunID:     result.RunID,
		Accepted:  true,
		Status:    "materialized",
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
