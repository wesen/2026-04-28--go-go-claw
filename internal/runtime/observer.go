package runtime

import (
	"context"

	pirpc "github.com/go-go-golems/claw-agent-runtime/internal/pi"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
)

// Observer receives best-effort runtime lifecycle notifications. Implementations
// must return quickly; the runtime treats observer callbacks as telemetry hooks
// and intentionally preserves the legacy SQLite write path even if no observer
// is installed.
type Observer interface {
	RunCreated(ctx context.Context, run store.Run)
	RunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool)
	ProcessOutput(ctx context.Context, runID string, source string, line string)
	RPCFrame(ctx context.Context, runID string, frame pirpc.Frame)
}

// ObserverHooks adapts optional function callbacks to Observer.
type ObserverHooks struct {
	OnRunCreated       func(ctx context.Context, run store.Run)
	OnRunStatusChanged func(ctx context.Context, runID string, status string, errMsg string, finished bool)
	OnProcessOutput    func(ctx context.Context, runID string, source string, line string)
	OnRPCFrame         func(ctx context.Context, runID string, frame pirpc.Frame)
}

func (h ObserverHooks) RunCreated(ctx context.Context, run store.Run) {
	if h.OnRunCreated != nil {
		h.OnRunCreated(ctx, run)
	}
}

func (h ObserverHooks) RunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool) {
	if h.OnRunStatusChanged != nil {
		h.OnRunStatusChanged(ctx, runID, status, errMsg, finished)
	}
}

func (h ObserverHooks) ProcessOutput(ctx context.Context, runID string, source string, line string) {
	if h.OnProcessOutput != nil {
		h.OnProcessOutput(ctx, runID, source, line)
	}
}

func (h ObserverHooks) RPCFrame(ctx context.Context, runID string, frame pirpc.Frame) {
	if h.OnRPCFrame != nil {
		h.OnRPCFrame(ctx, runID, frame)
	}
}

func (s *Service) notifyRunCreated(ctx context.Context, run store.Run) {
	if s != nil && s.Observer != nil {
		safeObserve(func() { s.Observer.RunCreated(ctx, run) })
	}
}

func (s *Service) notifyRunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool) {
	if s != nil && s.Observer != nil {
		safeObserve(func() { s.Observer.RunStatusChanged(ctx, runID, status, errMsg, finished) })
	}
}

func (s *Service) notifyProcessOutput(ctx context.Context, runID string, source string, line string) {
	if s != nil && s.Observer != nil {
		safeObserve(func() { s.Observer.ProcessOutput(ctx, runID, source, line) })
	}
}

func (s *Service) notifyRPCFrame(ctx context.Context, runID string, frame pirpc.Frame) {
	if s != nil && s.Observer != nil {
		safeObserve(func() { s.Observer.RPCFrame(ctx, runID, frame) })
	}
}

func safeObserve(fn func()) {
	defer func() { _ = recover() }()
	fn()
}
