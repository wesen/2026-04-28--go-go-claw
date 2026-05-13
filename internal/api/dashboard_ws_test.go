package api

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-go-golems/claw-agent-runtime/internal/dashboard"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

func TestDashboardWebSocketSubscribeSnapshotAndPing(t *testing.T) {
	rt := runtime.New(t.TempDir())
	dash, err := dashboard.NewService(dashboard.WithRuntime(rt))
	require.NoError(t, err)
	defer dash.Close()

	srv := httptest.NewServer(New(rt, WithDashboard(dash)).Handler())
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/dashboard/ws"
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)
	if resp != nil {
		defer resp.Body.Close()
	}
	defer conn.Close()

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	hello := readWSFrame(t, conn)
	require.Equal(t, "hello", hello["type"])
	require.NotEmpty(t, hello["connectionId"])

	require.NoError(t, conn.WriteJSON(map[string]any{
		"type":         "subscribe",
		"sessionId":    "ws-smoke-run",
		"sinceOrdinal": "0",
	}))

	first := readWSFrame(t, conn)
	second := readWSFrame(t, conn)
	frames := map[string]map[string]any{
		frameType(first):  first,
		frameType(second): second,
	}

	snapshot := frames["snapshot"]
	require.NotNil(t, snapshot, "expected snapshot frame in %#v / %#v", first, second)
	require.Equal(t, "ws-smoke-run", snapshot["sessionId"])
	require.Equal(t, "0", snapshot["ordinal"])

	subscribed := frames["subscribed"]
	require.NotNil(t, subscribed, "expected subscribed frame in %#v / %#v", first, second)
	require.Equal(t, "ws-smoke-run", subscribed["sessionId"])
	require.Equal(t, "0", subscribed["sinceOrdinal"])

	require.NoError(t, conn.WriteJSON(map[string]any{"type": "ping"}))
	pong := readWSFrame(t, conn)
	require.Equal(t, "pong", pong["type"])
}

func readWSFrame(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	_, raw, err := conn.ReadMessage()
	require.NoError(t, err)
	var frame map[string]any
	require.NoError(t, json.Unmarshal(raw, &frame), "raw frame: %s", string(raw))
	return frame
}

func frameType(frame map[string]any) string {
	typ, _ := frame["type"].(string)
	return typ
}
