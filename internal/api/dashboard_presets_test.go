package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/claw-agent-runtime/internal/dashboard"
	presetv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/presets/v1"
	"github.com/go-go-golems/claw-agent-runtime/internal/presets"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestDashboardPresetRoutesListDetailPreviewAndStart(t *testing.T) {
	runsDir := t.TempDir()
	rt := runtime.New(runsDir)
	dash, err := dashboard.NewService(dashboard.WithRuntime(rt))
	require.NoError(t, err)
	defer dash.Close()
	srv := New(rt, WithDashboard(dash), WithPresetMaterializer(presets.NewMaterializer(runsDir, presets.DefaultCatalog())))
	h := srv.Handler()

	resp := doJSON(t, h, http.MethodGet, "/api/dashboard/presets", nil)
	require.Equal(t, http.StatusOK, resp.Code)
	var list presetv1.PresetListResponse
	require.NoError(t, protojson.Unmarshal(resp.Body.Bytes(), &list))
	require.NotEmpty(t, list.Presets)
	require.Equal(t, uint32(1), list.SchemaVersion)
	require.Contains(t, resp.Body.String(), "schemaVersion")

	resp = doJSON(t, h, http.MethodGet, "/api/dashboard/presets/invoice-audit-v1", nil)
	require.Equal(t, http.StatusOK, resp.Code)
	var detail presetv1.PresetDetailResponse
	require.NoError(t, protojson.Unmarshal(resp.Body.Bytes(), &detail))
	require.Equal(t, "invoice-audit-v1", detail.Preset.Id)

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/preview", map[string]any{"parameters": map[string]any{"task": "Audit invoices now."}})
	require.Equal(t, http.StatusOK, resp.Code)
	var preview presetv1.PreviewResult
	require.NoError(t, protojson.Unmarshal(resp.Body.Bytes(), &preview))
	require.True(t, preview.Valid)
	require.Contains(t, preview.RenderedPrompt, "Audit invoices now.")

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/start", map[string]any{"runId": "api-run", "noDocker": true, "parameters": map[string]any{"task": "Audit via API."}})
	require.Equal(t, http.StatusAccepted, resp.Code)
	var start presetv1.StartPresetRunResponse
	require.NoError(t, protojson.Unmarshal(resp.Body.Bytes(), &start))
	require.True(t, start.Accepted)
	require.Equal(t, "starting", start.Status)
	require.Equal(t, "api-run", start.RunId)
	require.Equal(t, "api-run", start.SessionId)
	inputPath := filepath.Join(runsDir, "preset-runs", "api-run", "input.db")
	outputPath := filepath.Join(runsDir, "preset-runs", "api-run", "output.db")
	require.FileExists(t, inputPath)
	require.FileExists(t, outputPath)
	st, err := store.Open(outputPath)
	require.NoError(t, err)
	defer st.Close()
	run, err := st.GetRun(t.Context(), "api-run")
	require.NoError(t, err)
	require.Equal(t, inputPath, run.InputDBPath)
	require.Equal(t, outputPath, run.OutputDBPath)
}

func TestDashboardPresetRoutesErrors(t *testing.T) {
	runsDir := t.TempDir()
	rt := runtime.New(runsDir)
	dash, err := dashboard.NewService(dashboard.WithRuntime(rt))
	require.NoError(t, err)
	defer dash.Close()
	srv := New(rt, WithDashboard(dash), WithPresetMaterializer(presets.NewMaterializer(runsDir, presets.DefaultCatalog())))
	h := srv.Handler()

	resp := doJSON(t, h, http.MethodGet, "/api/dashboard/presets/missing", nil)
	require.Equal(t, http.StatusNotFound, resp.Code)

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/preview", map[string]any{"parameters": map[string]any{"task": "", "tone": "bad"}})
	require.Equal(t, http.StatusBadRequest, resp.Code)
	require.Contains(t, resp.Body.String(), "fieldErrors")
	var preview presetv1.PreviewResult
	require.NoError(t, protojson.Unmarshal(resp.Body.Bytes(), &preview))
	require.False(t, preview.Valid)
	require.NotEmpty(t, preview.FieldErrors)

	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/start", map[string]any{"runId": "dup", "noDocker": true, "parameters": map[string]any{"task": "Audit."}})
	require.Equal(t, http.StatusAccepted, resp.Code)
	resp = doJSON(t, h, http.MethodPost, "/api/dashboard/presets/invoice-audit-v1/start", map[string]any{"runId": "dup", "noDocker": true, "parameters": map[string]any{"task": "Audit."}})
	require.Equal(t, http.StatusConflict, resp.Code)
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if msg, ok := body.(proto.Message); ok {
			payload, err := protojson.Marshal(msg)
			require.NoError(t, err)
			_, _ = buf.Write(payload)
		} else {
			require.NoError(t, json.NewEncoder(&buf).Encode(body))
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}
