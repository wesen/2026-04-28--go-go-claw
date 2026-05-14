package dashboard

import (
	"context"
	"log"
	"sync"
	"time"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	pirpc "github.com/go-go-golems/claw-agent-runtime/internal/pi"
	"github.com/go-go-golems/claw-agent-runtime/internal/store"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"google.golang.org/protobuf/proto"
)

type runtimeObserver struct {
	mu      sync.RWMutex
	runs    map[string]observedRun
	mapper  DeltaCoalescer
	options FrameMapOptions
}

type observedRun struct {
	publisher sessionstream.EventPublisher
	command   *dashboardv1.StartRunCommand
}

func newRuntimeObserver() *runtimeObserver {
	return &runtimeObserver{runs: map[string]observedRun{}, mapper: ImmediateCoalescer{}}
}

func (o *runtimeObserver) register(runID string, pub sessionstream.EventPublisher, cmd *dashboardv1.StartRunCommand) {
	if o == nil || runID == "" || pub == nil {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.runs[runID] = observedRun{publisher: pub, command: clone(cmd)}
	log.Printf("dashboard observer: registered run_id=%s input=%q output=%q pi_mode=%q", runID, cmd.GetInputDbPath(), cmd.GetOutputDbPath(), cmd.GetPiMode())
}

func (o *runtimeObserver) lookup(runID string) (observedRun, bool) {
	if o == nil {
		return observedRun{}, false
	}
	o.mu.RLock()
	defer o.mu.RUnlock()
	run, ok := o.runs[runID]
	return run, ok
}

func (o *runtimeObserver) RunCreated(ctx context.Context, run store.Run) {
	observed, ok := o.lookup(run.ID)
	if !ok {
		return
	}
	cmd := observed.command
	payload := &dashboardv1.ClawRunCreated{
		RunId:        run.ID,
		InputDbPath:  firstNonEmpty(run.InputDBPath, cmd.GetInputDbPath()),
		OutputDbPath: firstNonEmpty(run.OutputDBPath, cmd.GetOutputDbPath()),
		AgentImage:   firstNonEmpty(run.AgentImage, cmd.GetAgentImage()),
		Prompt:       cmd.GetPrompt(),
		StartedAtMs:  run.StartedAt.UnixMilli(),
	}
	log.Printf("dashboard observer: run created run_id=%s input=%q output=%q", run.ID, payload.GetInputDbPath(), payload.GetOutputDbPath())
	o.publishRunAndDashboard(ctx, observed.publisher, EventClawRunCreated, payload)
}

func (o *runtimeObserver) RunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool) {
	observed, ok := o.lookup(runID)
	if !ok {
		return
	}
	payload := &dashboardv1.ClawRunStatusChanged{RunId: runID, Status: status, Error: errMsg}
	if finished {
		payload.FinishedAtMs = time.Now().UnixMilli()
	}
	log.Printf("dashboard observer: run status run_id=%s status=%s finished=%t error=%q", runID, status, finished, errMsg)
	o.publishRunAndDashboard(ctx, observed.publisher, EventClawRunStatusChanged, payload)
}

func (o *runtimeObserver) ProcessOutput(ctx context.Context, runID string, source string, line string) {
	observed, ok := o.lookup(runID)
	if !ok {
		return
	}
	log.Printf("dashboard observer: process output run_id=%s source=%s bytes=%d", runID, source, len(line))
	_ = observed.publisher.Publish(ctx, sessionstream.Event{Name: EventClawProcessOutput, SessionId: sessionstream.SessionId(runID), Payload: &dashboardv1.ClawProcessOutput{RunId: runID, Source: source, Line: line}})
}

func (o *runtimeObserver) RPCFrame(ctx context.Context, runID string, frame pirpc.Frame) {
	observed, ok := o.lookup(runID)
	if !ok {
		return
	}
	mapper := o.mapper
	if mapper == nil {
		mapper = ImmediateCoalescer{Options: o.options}
	}
	events, err := mapper.MapFrame(runID, frame)
	if err != nil {
		return
	}
	for _, ev := range events {
		if ev.SessionId == "" {
			ev.SessionId = sessionstream.SessionId(runID)
		}
		_ = observed.publisher.Publish(ctx, ev)
	}
}

func (o *runtimeObserver) publishRunAndDashboard(ctx context.Context, pub sessionstream.EventPublisher, name string, payload proto.Message) {
	_ = pub.Publish(ctx, sessionstream.Event{Name: name, SessionId: sessionstream.SessionId(eventRunID(payload)), Payload: proto.Clone(payload)})
	_ = pub.Publish(ctx, sessionstream.Event{Name: name, SessionId: DashboardSessionID, Payload: proto.Clone(payload)})
}

func eventRunID(payload proto.Message) string {
	switch p := payload.(type) {
	case *dashboardv1.ClawRunCreated:
		return p.GetRunId()
	case *dashboardv1.ClawRunStatusChanged:
		return p.GetRunId()
	default:
		return ""
	}
}
