package dashboard

import (
	"context"
	"testing"
	"time"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

type testTimelineView struct {
	ordinal  uint64
	entities map[string]sessionstream.TimelineEntity
}

func newTestView(entities ...sessionstream.TimelineEntity) *testTimelineView {
	v := &testTimelineView{entities: map[string]sessionstream.TimelineEntity{}}
	for _, entity := range entities {
		v.entities[entity.Kind+"/"+entity.Id] = entity
	}
	return v
}

func (v *testTimelineView) Get(kind, id string) (sessionstream.TimelineEntity, bool) {
	entity, ok := v.entities[kind+"/"+id]
	return entity, ok
}

func (v *testTimelineView) List(kind string) []sessionstream.TimelineEntity {
	out := []sessionstream.TimelineEntity{}
	for _, entity := range v.entities {
		if entity.Kind == kind {
			out = append(out, entity)
		}
	}
	return out
}

func (v *testTimelineView) Ordinal() uint64 { return v.ordinal }

func TestProjectRunCreated(t *testing.T) {
	now := time.UnixMilli(1234)
	upserts := project(t, sessionstream.Event{Name: EventClawRunCreated, Payload: &dashboardv1.ClawRunCreated{RunId: "run-1", InputDbPath: "in.db", OutputDbPath: "out.db", AgentImage: "img", Prompt: "do it"}}, newTestView(), now)
	require.Len(t, upserts, 1)
	assertEntityAndUIParity(t, upserts[0])
	require.Equal(t, EntityClawRun, upserts[0].Entity.Kind)
	require.Equal(t, UIClawRunUpsert, upserts[0].UIEvent.Name)

	entity := requirePayload[*dashboardv1.ClawRunEntity](t, upserts[0].Entity.Payload)
	require.Equal(t, "run-1", entity.GetRunId())
	require.Equal(t, "starting", entity.GetStatus())
	require.Equal(t, int64(1234), entity.GetStartedAtMs())
}

func TestProjectRunStatusChangedMergesExistingRun(t *testing.T) {
	existing := &dashboardv1.ClawRunEntity{RunId: "run-1", InputDbPath: "in.db", Status: "starting", Prompt: "hello"}
	view := newTestView(sessionstream.TimelineEntity{Kind: EntityClawRun, Id: "run-1", Payload: existing})

	upserts := project(t, sessionstream.Event{Name: EventClawRunStatusChanged, Payload: &dashboardv1.ClawRunStatusChanged{RunId: "run-1", Status: "failed", Error: "boom", FinishedAtMs: 99}}, view, time.UnixMilli(100))
	require.Len(t, upserts, 1)
	assertEntityAndUIParity(t, upserts[0])

	entity := requirePayload[*dashboardv1.ClawRunEntity](t, upserts[0].Entity.Payload)
	require.Equal(t, "in.db", entity.GetInputDbPath())
	require.Equal(t, "hello", entity.GetPrompt())
	require.Equal(t, "failed", entity.GetStatus())
	require.Equal(t, "boom", entity.GetError())
}

func TestProjectTextDeltaAccumulatesFromView(t *testing.T) {
	existing := &dashboardv1.ClawMessageEntity{MessageId: "msg-1", RunId: "run-1", Role: "assistant", Text: "hello ", Streaming: true, CreatedAtMs: 1}
	view := newTestView(sessionstream.TimelineEntity{Kind: EntityClawMessage, Id: "msg-1", Payload: existing})

	upserts := project(t, sessionstream.Event{Name: EventClawAgentTextDelta, Payload: &dashboardv1.ClawAgentTextDelta{RunId: "run-1", MessageId: "msg-1", Role: "assistant", Chunk: "world", Streaming: true}}, view, time.UnixMilli(10))
	require.Len(t, upserts, 1)
	assertEntityAndUIParity(t, upserts[0])

	entity := requirePayload[*dashboardv1.ClawMessageEntity](t, upserts[0].Entity.Payload)
	require.Equal(t, "hello world", entity.GetText())
	require.True(t, entity.GetStreaming())
	require.Equal(t, int64(1), entity.GetCreatedAtMs())
	require.Equal(t, int64(10), entity.GetUpdatedAtMs())
}

func TestProjectTextDeltaUsesAccumulatedTextWhenProvided(t *testing.T) {
	upserts := project(t, sessionstream.Event{Name: EventClawAgentTextDelta, Payload: &dashboardv1.ClawAgentTextDelta{RunId: "run-1", MessageId: "msg-1", Role: "assistant", Chunk: "ignored", AccumulatedText: "authoritative", Streaming: true}}, newTestView(), time.UnixMilli(10))
	require.Len(t, upserts, 1)
	entity := requirePayload[*dashboardv1.ClawMessageEntity](t, upserts[0].Entity.Payload)
	require.Equal(t, "authoritative", entity.GetText())
}

func TestProjectThinkingDeltaAccumulates(t *testing.T) {
	existing := &dashboardv1.ClawThinkingEntity{MessageId: "think-1", RunId: "run-1", Text: "plan ", Streaming: true}
	view := newTestView(sessionstream.TimelineEntity{Kind: EntityClawThinking, Id: "think-1", Payload: existing})
	upserts := project(t, sessionstream.Event{Name: EventClawAgentThinkingDelta, Payload: &dashboardv1.ClawAgentThinkingDelta{RunId: "run-1", MessageId: "think-1", Chunk: "more", Streaming: true}}, view, time.UnixMilli(10))
	require.Len(t, upserts, 1)
	assertEntityAndUIParity(t, upserts[0])
	entity := requirePayload[*dashboardv1.ClawThinkingEntity](t, upserts[0].Entity.Payload)
	require.Equal(t, "plan more", entity.GetText())
}

func TestProjectToolLifecycle(t *testing.T) {
	started := project(t, sessionstream.Event{Name: EventClawToolExecutionStarted, Payload: &dashboardv1.ClawToolExecutionStarted{RunId: "run-1", ToolCallId: "tool-1", ToolName: "bash", Input: "ls"}}, newTestView(), time.UnixMilli(10))
	require.Len(t, started, 1)
	assertEntityAndUIParity(t, started[0])
	startEntity := requirePayload[*dashboardv1.ClawToolExecutionEntity](t, started[0].Entity.Payload)
	require.Equal(t, "executing", startEntity.GetStatus())

	view := newTestView(started[0].Entity)
	updated := project(t, sessionstream.Event{Name: EventClawToolExecutionUpdate, Payload: &dashboardv1.ClawToolExecutionUpdate{RunId: "run-1", ToolCallId: "tool-1", OutputDelta: "file\n"}}, view, time.UnixMilli(20))
	view = newTestView(updated[0].Entity)
	finished := project(t, sessionstream.Event{Name: EventClawToolExecutionFinished, Payload: &dashboardv1.ClawToolExecutionFinished{RunId: "run-1", ToolCallId: "tool-1", Status: "completed", DurationMs: 50}}, view, time.UnixMilli(60))
	finishEntity := requirePayload[*dashboardv1.ClawToolExecutionEntity](t, finished[0].Entity.Payload)
	require.Equal(t, "bash", finishEntity.GetToolName())
	require.Equal(t, "file\n", finishEntity.GetResult())
	require.Equal(t, "completed", finishEntity.GetStatus())
	require.Equal(t, int64(50), finishEntity.GetDurationMs())
}

func TestProjectBashExecution(t *testing.T) {
	upserts := project(t, sessionstream.Event{Name: EventClawBashExecution, Payload: &dashboardv1.ClawBashExecution{RunId: "run-1", ExecutionId: "exec-1", Command: "ls", Output: "file", ExitCode: 0}}, newTestView(), time.UnixMilli(123))
	require.Len(t, upserts, 1)
	assertEntityAndUIParity(t, upserts[0])
	entity := requirePayload[*dashboardv1.ClawBashExecutionEntity](t, upserts[0].Entity.Payload)
	require.Equal(t, "exec-1", entity.GetExecutionId())
	require.Equal(t, int64(123), entity.GetExecutedAtMs())
}

func TestProjectProcessOutputAccumulatesBySource(t *testing.T) {
	first := project(t, sessionstream.Event{Name: EventClawProcessOutput, Payload: &dashboardv1.ClawProcessOutput{RunId: "run-1", Source: "stdout", Line: "line one"}}, newTestView(), time.UnixMilli(10))
	require.Len(t, first, 1)
	assertEntityAndUIParity(t, first[0])

	view := newTestView(first[0].Entity)
	second := project(t, sessionstream.Event{Name: EventClawProcessOutput, Payload: &dashboardv1.ClawProcessOutput{RunId: "run-1", Source: "stdout", Line: "line two"}}, view, time.UnixMilli(20))
	require.Len(t, second, 1)

	entity := requirePayload[*dashboardv1.ClawMessageEntity](t, second[0].Entity.Payload)
	require.Equal(t, "run-1", entity.GetRunId())
	require.Equal(t, "stdout", entity.GetRole())
	require.Equal(t, "line one\nline two", entity.GetText())
	require.True(t, entity.GetStreaming())
	require.Equal(t, int64(10), entity.GetCreatedAtMs())
	require.Equal(t, int64(20), entity.GetUpdatedAtMs())
}

func TestProjectRawFrame(t *testing.T) {
	upserts := project(t, sessionstream.Event{Name: EventClawRawFrame, Payload: &dashboardv1.ClawRawFrameEvent{RunId: "run-1", FrameType: "future_event", RawJson: `{"type":"future_event"}`}}, newTestView(), time.UnixMilli(123))
	require.Len(t, upserts, 1)
	assertEntityAndUIParity(t, upserts[0])
	entity := requirePayload[*dashboardv1.ClawRawFrameEntity](t, upserts[0].Entity.Payload)
	require.NotEmpty(t, entity.GetFrameId())
	require.Equal(t, "future_event", entity.GetFrameType())
}

func TestProjectionAdaptersUseSharedProjector(t *testing.T) {
	ev := sessionstream.Event{Name: EventClawRunCreated, Payload: &dashboardv1.ClawRunCreated{RunId: "run-1"}}
	entities, err := TimelineProjection(context.Background(), ev, nil, newTestView())
	require.NoError(t, err)
	require.Len(t, entities, 1)

	events, err := UIProjection(context.Background(), ev, nil, newTestView())
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, EntityClawRun, entities[0].Kind)
	require.Equal(t, UIClawRunUpsert, events[0].Name)
}

func TestProjectUnsupportedPayloadReturnsError(t *testing.T) {
	_, err := ProjectClawEvent(context.Background(), sessionstream.Event{Name: "unsupported", Payload: &dashboardv1.StartRunCommand{}}, newTestView(), time.Now())
	require.Error(t, err)
}

func project(t *testing.T, ev sessionstream.Event, view sessionstream.TimelineView, now time.Time) []ProjectedUpsert {
	t.Helper()
	upserts, err := ProjectClawEvent(context.Background(), ev, view, now)
	require.NoError(t, err)
	return upserts
}

func requirePayload[T proto.Message](t *testing.T, msg proto.Message) T {
	t.Helper()
	payload, ok := msg.(T)
	require.True(t, ok, "payload has type %T", msg)
	return payload
}

func assertEntityAndUIParity(t *testing.T, upsert ProjectedUpsert) {
	t.Helper()
	require.NotEmpty(t, upsert.Entity.Kind)
	require.NotEmpty(t, upsert.Entity.Id)
	require.NotNil(t, upsert.Entity.Payload)
	require.NotEmpty(t, upsert.UIEvent.Name)
	require.NotNil(t, upsert.UIEvent.Payload)

	switch payload := upsert.UIEvent.Payload.(type) {
	case *dashboardv1.ClawRunUpsert:
		require.Equal(t, EntityClawRun, upsert.Entity.Kind)
		require.True(t, proto.Equal(upsert.Entity.Payload, payload.GetRun()))
	case *dashboardv1.ClawMessageUpsert:
		require.Equal(t, EntityClawMessage, upsert.Entity.Kind)
		require.True(t, proto.Equal(upsert.Entity.Payload, payload.GetMessage()))
	case *dashboardv1.ClawToolExecutionUpsert:
		require.Equal(t, EntityClawToolExecution, upsert.Entity.Kind)
		require.True(t, proto.Equal(upsert.Entity.Payload, payload.GetToolExecution()))
	case *dashboardv1.ClawBashExecutionUpsert:
		require.Equal(t, EntityClawBashExecution, upsert.Entity.Kind)
		require.True(t, proto.Equal(upsert.Entity.Payload, payload.GetBashExecution()))
	case *dashboardv1.ClawThinkingUpsert:
		require.Equal(t, EntityClawThinking, upsert.Entity.Kind)
		require.True(t, proto.Equal(upsert.Entity.Payload, payload.GetThinking()))
	case *dashboardv1.ClawRawFrameUpsert:
		require.Equal(t, EntityClawRawFrame, upsert.Entity.Kind)
		require.True(t, proto.Equal(upsert.Entity.Payload, payload.GetRawFrame()))
	default:
		t.Fatalf("unexpected UI payload type %T", payload)
	}
}
