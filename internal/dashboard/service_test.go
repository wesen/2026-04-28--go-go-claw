package dashboard

import (
	"context"
	"testing"
	"time"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	pirpc "github.com/go-go-golems/claw-agent-runtime/internal/pi"
	"github.com/go-go-golems/claw-agent-runtime/internal/runtime"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"github.com/stretchr/testify/require"
)

func TestNewServiceWiresHubStoreAndWebSocket(t *testing.T) {
	svc, err := NewService(WithRuntime(runtime.New(t.TempDir())))
	require.NoError(t, err)
	defer svc.Close()
	require.NotNil(t, svc.Hub())
	require.NotNil(t, svc.WebSocketHandler())

	snap, err := svc.Snapshot(context.Background(), DashboardSessionID)
	require.NoError(t, err)
	require.Equal(t, DashboardSessionID, snap.SessionId)
}

func TestStartRunRejectsSessionMismatch(t *testing.T) {
	svc, err := NewService(WithRuntime(runtime.New(t.TempDir())))
	require.NoError(t, err)
	defer svc.Close()

	err = svc.SubmitStartRun(context.Background(), sessionstream.SessionId("run-a"), &dashboardv1.StartRunCommand{RunId: "run-b", InputDbPath: "in.db"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "run_id/session mismatch")
}

func TestRuntimeObserverPublishesRunEventsToRunAndDashboardSessions(t *testing.T) {
	obs := newRuntimeObserver()
	pub := &recordingPublisher{}
	cmd := &dashboardv1.StartRunCommand{RunId: "run-1", InputDbPath: "in.db", OutputDbPath: "out.db", AgentImage: "img", Prompt: "prompt"}
	obs.register("run-1", pub, cmd)

	obs.RunCreated(context.Background(), store.Run{ID: "run-1", InputDBPath: "in.db", OutputDBPath: "out.db", AgentImage: "img", StartedAt: time.UnixMilli(123)})
	require.Len(t, pub.events, 2)
	require.Equal(t, sessionstream.SessionId("run-1"), pub.events[0].SessionId)
	require.Equal(t, DashboardSessionID, pub.events[1].SessionId)
	require.Equal(t, EventClawRunCreated, pub.events[0].Name)
	created := requirePayload[*dashboardv1.ClawRunCreated](t, pub.events[0].Payload)
	require.Equal(t, "prompt", created.GetPrompt())

	obs.RunStatusChanged(context.Background(), "run-1", "running", "", false)
	require.Len(t, pub.events, 4)
	require.Equal(t, EventClawRunStatusChanged, pub.events[2].Name)
	require.Equal(t, DashboardSessionID, pub.events[3].SessionId)
}

func TestRuntimeObserverMapsRPCFrame(t *testing.T) {
	obs := newRuntimeObserver()
	pub := &recordingPublisher{}
	obs.register("run-1", pub, &dashboardv1.StartRunCommand{RunId: "run-1"})
	obs.RPCFrame(context.Background(), "run-1", pirpc.Frame{Type: "agent_start", Raw: []byte(`{"type":"agent_start"}`)})
	require.Len(t, pub.events, 1)
	require.Equal(t, EventClawAgentStarted, pub.events[0].Name)
	require.Equal(t, sessionstream.SessionId("run-1"), pub.events[0].SessionId)
}

func TestUnsupportedControlCommandsReturnExplicitErrors(t *testing.T) {
	svc, err := NewService(WithRuntime(runtime.New(t.TempDir())))
	require.NoError(t, err)
	defer svc.Close()

	err = svc.Hub().Submit(context.Background(), sessionstream.SessionId("run-1"), CommandStopRun, &dashboardv1.StopRunCommand{RunId: "run-1"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "not supported")
}

type recordingPublisher struct {
	events []sessionstream.Event
}

func (p *recordingPublisher) Publish(_ context.Context, ev sessionstream.Event) error {
	p.events = append(p.events, ev)
	return nil
}
