package dashboard

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

type staticSnapshotProvider struct {
	snap sessionstream.Snapshot
}

func (p staticSnapshotProvider) Snapshot(context.Context, sessionstream.SessionId) (sessionstream.Snapshot, error) {
	return p.snap, nil
}

func TestProtoWebSocketPublishesAnyPayloads(t *testing.T) {
	ws, err := newProtoWSServer(staticSnapshotProvider{snap: sessionstream.Snapshot{SessionId: "dashboard"}})
	require.NoError(t, err)

	srv := httptest.NewServer(ws)
	defer srv.Close()

	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	require.NoError(t, err)
	if resp != nil {
		defer resp.Body.Close()
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	hello := readDashboardProtoWSFrame(t, conn)
	require.Contains(t, hello, "hello")

	require.NoError(t, conn.WriteJSON(map[string]any{"subscribe": map[string]any{"sessionId": "dashboard", "sinceSnapshotOrdinal": "0"}}))
	_ = readDashboardProtoWSFrame(t, conn) // snapshot
	_ = readDashboardProtoWSFrame(t, conn) // subscribed

	require.NoError(t, ws.PublishUI(context.Background(), "dashboard", 7, []sessionstream.UIEvent{{
		Name: UIClawRunUpsert,
		Payload: &dashboardv1.ClawRunUpsert{Run: &dashboardv1.ClawRunEntity{
			RunId:       "run-1",
			Status:      "running",
			StartedAtMs: 1710000000000,
		}},
	}}))

	frame := readDashboardProtoWSFrame(t, conn)
	uiEvent := nestedFrame(t, frame, "uiEvent")
	require.Equal(t, "dashboard", uiEvent["sessionId"])
	require.Equal(t, "7", uiEvent["eventOrdinal"])
	require.Equal(t, UIClawRunUpsert, uiEvent["name"])
	payload := asTestMap(uiEvent["payload"])
	require.Equal(t, "type.googleapis.com/claw.dashboard.v1.ClawRunUpsert", payload["@type"])
	run := asTestMap(payload["run"])
	require.Equal(t, "run-1", run["runId"])
	require.Equal(t, "running", run["status"])
	require.Equal(t, "1710000000000", run["startedAtMs"])
}

func readDashboardProtoWSFrame(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	_, raw, err := conn.ReadMessage()
	require.NoError(t, err)
	var frame map[string]any
	require.NoError(t, json.Unmarshal(raw, &frame), "raw frame: %s", string(raw))
	return frame
}

func nestedFrame(t *testing.T, frame map[string]any, name string) map[string]any {
	t.Helper()
	payload := asTestMap(frame[name])
	require.NotNil(t, payload, "missing %s in %#v", name, frame)
	return payload
}

func asTestMap(value any) map[string]any {
	payload, _ := value.(map[string]any)
	return payload
}
