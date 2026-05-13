package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/claw-agent-runtime/internal/presets"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	"github.com/stretchr/testify/require"
)

func TestDashboardPresetRoutesListDetailPreviewAndStart(t *testing.T) {
	runsDir := t.TempDir()
	srv := New(runtime.New(runsDir), WithPresetMaterializer(presets.NewMaterializer(runsDir, presets.DefaultCatalog())))
	h := srv.Handler()

	resp := doJSON(t, h, http.MethodGet, "/api/dashboard/presets", nil)
	require.Equal(t, http.StatusOK, resp.Code)
	var list presets.PresetListResponse
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &list))
	require.NotEmpty(t, list.Presets)

	resp = doJSON(t, h, http.MethodGet, "/api/dashboard/presets/invoice-audit-v1", nil)
	require.Equal(t, http.StatusOK, resp.Code)
	var detail presets.PresetDetailResponse
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &detail))
	require.Equal(t, "invoice-audit-v1", detail.Preset.ID)

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/preview", map[string]any{"parameters": map[string]any{"task": "Audit invoices now."}})
	require.Equal(t, http.StatusOK, resp.Code)
	var preview presets.PreviewResult
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &preview))
	require.True(t, preview.Valid)
	require.Contains(t, preview.RenderedPrompt, "Audit invoices now.")

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/start", map[string]any{"run_id": "api-run", "parameters": map[string]any{"task": "Audit via API."}})
	require.Equal(t, http.StatusAccepted, resp.Code)
	var start presets.StartPresetRunResponse
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &start))
	require.True(t, start.Accepted)
	require.Equal(t, "materialized", start.Status)
	require.Equal(t, "api-run", start.RunID)
	require.FileExists(t, filepath.Join(runsDir, "preset-runs", "api-run", "input.db"))
	require.FileExists(t, filepath.Join(runsDir, "preset-runs", "api-run", "output.db"))
}

func TestDashboardPresetRoutesErrors(t *testing.T) {
	runsDir := t.TempDir()
	srv := New(runtime.New(runsDir), WithPresetMaterializer(presets.NewMaterializer(runsDir, presets.DefaultCatalog())))
	h := srv.Handler()

	resp := doJSON(t, h, http.MethodGet, "/api/dashboard/presets/missing", nil)
	require.Equal(t, http.StatusNotFound, resp.Code)

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/preview", map[string]any{"parameters": map[string]any{"task": "", "tone": "bad"}})
	require.Equal(t, http.StatusBadRequest, resp.Code)
	require.Contains(t, resp.Body.String(), "fieldErrors")

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/start", map[string]any{"run_id": "dup", "parameters": map[string]any{"task": "Audit."}})
	require.Equal(t, http.StatusAccepted, resp.Code)
	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/start", map[string]any{"run_id": "dup", "parameters": map[string]any{"task": "Audit."}})
	require.Equal(t, http.StatusConflict, resp.Code)
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}
