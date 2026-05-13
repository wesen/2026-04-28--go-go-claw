package runtime

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	pirpc "github.com/go-go-golems/claw-agent-runtime/internal/pi"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
	"github.com/stretchr/testify/require"
)

func TestObserverHooks(t *testing.T) {
	ctx := context.Background()
	var called []string
	hooks := ObserverHooks{
		OnRunCreated:       func(context.Context, store.Run) { called = append(called, "created") },
		OnRunStatusChanged: func(context.Context, string, string, string, bool) { called = append(called, "status") },
		OnProcessOutput:    func(context.Context, string, string, string) { called = append(called, "output") },
		OnRPCFrame:         func(context.Context, string, pirpc.Frame) { called = append(called, "rpc") },
	}

	hooks.RunCreated(ctx, store.Run{ID: "run-1"})
	hooks.RunStatusChanged(ctx, "run-1", "running", "", false)
	hooks.ProcessOutput(ctx, "run-1", "stdout", "hello")
	hooks.RPCFrame(ctx, "run-1", pirpc.Frame{Type: "agent_start"})
	require.Equal(t, []string{"created", "status", "output", "rpc"}, called)
}

func TestRuntimeNotifyObserverPanicDoesNotCrash(t *testing.T) {
	rt := New(t.TempDir()).WithObserver(ObserverHooks{OnRunCreated: func(context.Context, store.Run) { panic("boom") }})
	require.NotPanics(t, func() { rt.notifyRunCreated(context.Background(), store.Run{ID: "run-1"}) })
}

func TestStreamLinesPreservesLegacyStoreAndNotifiesObserver(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "out.db"))
	require.NoError(t, err)
	defer st.Close()
	require.NoError(t, st.Init(ctx))
	require.NoError(t, st.InsertRun(ctx, store.Run{ID: "run-1", InputDBPath: "in.db", OutputDBPath: "out.db", AgentImage: "img", Status: "running"}))

	var observed []string
	rt := New(t.TempDir()).WithObserver(ObserverHooks{OnProcessOutput: func(_ context.Context, runID string, source string, line string) {
		observed = append(observed, runID+":"+source+":"+line)
	}})

	var wg sync.WaitGroup
	wg.Add(1)
	rt.streamLines(ctx, &wg, strings.NewReader("hello\n\nworld\n"), st, "run-1", "process_stdout")
	wg.Wait()

	messages, err := st.ListMessages(ctx, "run-1", 0, 10)
	require.NoError(t, err)
	require.Len(t, messages, 2)
	require.Equal(t, "hello", messages[0].Content)
	require.Equal(t, "world", messages[1].Content)
	require.Equal(t, []string{"run-1:stdout:hello", "run-1:stdout:world"}, observed)
}
