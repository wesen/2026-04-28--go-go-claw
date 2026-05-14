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
	helloPayload := oneofFrame(t, hello, "hello")
	require.NotEmpty(t, helloPayload["connectionId"])

	require.NoError(t, conn.WriteJSON(map[string]any{
		"subscribe": map[string]any{
			"sessionId":            "ws-smoke-run",
			"sinceSnapshotOrdinal": "0",
		},
	}))

	first := readWSFrame(t, conn)
	second := readWSFrame(t, conn)
	frames := map[string]map[string]any{
		oneofCase(first):  oneofPayload(first),
		oneofCase(second): oneofPayload(second),
	}

	snapshot := frames["snapshot"]
	require.NotNil(t, snapshot, "expected snapshot frame in %#v / %#v", first, second)
	require.Equal(t, "ws-smoke-run", snapshot["sessionId"])
	require.Zero(t, ordinalStringOrZero(snapshot["snapshotOrdinal"]))

	subscribed := frames["subscribed"]
	require.NotNil(t, subscribed, "expected subscribed frame in %#v / %#v", first, second)
	require.Equal(t, "ws-smoke-run", subscribed["sessionId"])
	require.Zero(t, ordinalStringOrZero(subscribed["sinceSnapshotOrdinal"]))

	require.NoError(t, conn.WriteJSON(map[string]any{"ping": map[string]any{"nonce": "n1"}}))
	pong := readWSFrame(t, conn)
	pongPayload := oneofFrame(t, pong, "pong")
	require.Equal(t, "n1", pongPayload["nonce"])
}

func readWSFrame(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	_, raw, err := conn.ReadMessage()
	require.NoError(t, err)
	var frame map[string]any
	require.NoError(t, json.Unmarshal(raw, &frame), "raw frame: %s", string(raw))
	return frame
}

func oneofFrame(t *testing.T, frame map[string]any, name string) map[string]any {
	t.Helper()
	require.Equal(t, name, oneofCase(frame), "frame: %#v", frame)
	return oneofPayload(frame)
}

func oneofCase(frame map[string]any) string {
	for _, name := range []string{"hello", "snapshot", "subscribed", "unsubscribed", "uiEvent", "error", "ping", "pong"} {
		if _, ok := frame[name]; ok {
			return name
		}
	}
	return ""
}

func oneofPayload(frame map[string]any) map[string]any {
	payload, _ := frame[oneofCase(frame)].(map[string]any)
	return payload
}

func ordinalStringOrZero(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
