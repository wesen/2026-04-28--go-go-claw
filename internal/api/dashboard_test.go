package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-go-golems/claw-agent-runtime/internal/dashboard"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	"github.com/stretchr/testify/require"
)

func TestDashboardRoutesReturnServiceUnavailableWhenNotConfigured(t *testing.T) {
	srv := httptest.NewServer(New(runtime.New(t.TempDir())).Handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/dashboard/sessions/run-1")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Contains(t, body["error"], "dashboard service not initialized")
}

func TestDashboardSnapshotRouteReturnsEmptySnapshot(t *testing.T) {
	dash, err := dashboard.NewService(dashboard.WithRuntime(runtime.New(t.TempDir())))
	require.NoError(t, err)
	defer dash.Close()

	srv := httptest.NewServer(New(runtime.New(t.TempDir()), WithDashboard(dash)).Handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/dashboard/sessions/run-empty")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body dashboardSnapshotResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "run-empty", body.SessionID)
	require.Equal(t, "0", body.SnapshotOrdinal)
	require.Equal(t, "idle", body.Status)
	require.Empty(t, body.Entities)
}

func TestDashboardControlRoutesReturnExplicitUnsupportedError(t *testing.T) {
	rt := runtime.New(t.TempDir())
	dash, err := dashboard.NewService(dashboard.WithRuntime(rt))
	require.NoError(t, err)
	defer dash.Close()

	srv := httptest.NewServer(New(rt, WithDashboard(dash)).Handler())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/dashboard/sessions/run-1/stop", "application/json", nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusNotImplemented, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Contains(t, body["error"], "not supported")
}

func TestLegacyHealthRouteStillWorksWithDashboardConfigured(t *testing.T) {
	rt := runtime.New(t.TempDir())
	dash, err := dashboard.NewService(dashboard.WithRuntime(rt))
	require.NoError(t, err)
	defer dash.Close()

	srv := httptest.NewServer(New(rt, WithDashboard(dash)).Handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/healthz")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, true, body["ok"])
}
