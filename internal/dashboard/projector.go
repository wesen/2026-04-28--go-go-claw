package dashboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"google.golang.org/protobuf/proto"
)

// ProjectedUpsert is the shared projection result used by both sessionstream
// timeline and UI projection adapters. Keeping these together prevents the UI
// event payload from drifting away from the entity persisted to the hydration
// store.
type ProjectedUpsert struct {
	Entity  sessionstream.TimelineEntity
	UIEvent sessionstream.UIEvent
}

// ProjectClawEvent maps one typed dashboard backend event into entity upserts
// and matching entity-wrapper UI events.
func ProjectClawEvent(_ context.Context, ev sessionstream.Event, view sessionstream.TimelineView, now time.Time) ([]ProjectedUpsert, error) {
	if now.IsZero() {
		now = time.Now()
	}
	switch payload := ev.Payload.(type) {
	case *dashboardv1.ClawRunCreated:
		entity := &dashboardv1.ClawRunEntity{
			RunId:        payload.GetRunId(),
			InputDbPath:  payload.GetInputDbPath(),
			OutputDbPath: payload.GetOutputDbPath(),
			AgentImage:   payload.GetAgentImage(),
			Prompt:       payload.GetPrompt(),
			Status:       "starting",
			StartedAtMs:  firstInt64(payload.GetStartedAtMs(), now.UnixMilli()),
		}
		return wrapRun(entity), nil
	case *dashboardv1.ClawRunStatusChanged:
		entity := currentRunEntity(view, payload.GetRunId())
		entity.RunId = firstNonEmpty(payload.GetRunId(), entity.GetRunId())
		entity.Status = payload.GetStatus()
		entity.Error = payload.GetError()
		entity.FinishedAtMs = payload.GetFinishedAtMs()
		entity.DurationMs = payload.GetDurationMs()
		return wrapRun(entity), nil
	case *dashboardv1.ClawAgentStarted:
		entity := currentRunEntity(view, payload.GetRunId())
		entity.RunId = firstNonEmpty(payload.GetRunId(), entity.GetRunId())
		if entity.Status == "" || entity.Status == "starting" {
			entity.Status = "running"
		}
		return wrapRun(entity), nil
	case *dashboardv1.ClawAgentEnded:
		entity := currentRunEntity(view, payload.GetRunId())
		entity.RunId = firstNonEmpty(payload.GetRunId(), entity.GetRunId())
		if payload.GetStatus() != "" {
			entity.Status = payload.GetStatus()
		}
		return wrapRun(entity), nil
	case *dashboardv1.ClawAgentTextDelta:
		entity := currentMessageEntity(view, payload.GetMessageId())
		entity.MessageId = payload.GetMessageId()
		entity.RunId = payload.GetRunId()
		entity.Role = payload.GetRole()
		if payload.GetAccumulatedText() != "" {
			entity.Text = payload.GetAccumulatedText()
		} else {
			entity.Text += payload.GetChunk()
		}
		entity.Streaming = payload.GetStreaming()
		if entity.CreatedAtMs == 0 {
			entity.CreatedAtMs = now.UnixMilli()
		}
		entity.UpdatedAtMs = now.UnixMilli()
		return wrapMessage(entity), nil
	case *dashboardv1.ClawAgentTextFinished:
		entity := currentMessageEntity(view, payload.GetMessageId())
		entity.MessageId = payload.GetMessageId()
		entity.RunId = payload.GetRunId()
		entity.Role = firstNonEmpty(payload.GetRole(), entity.GetRole())
		entity.Text = firstNonEmpty(payload.GetText(), entity.GetText())
		entity.Streaming = false
		entity.FinishReason = payload.GetFinishReason()
		if entity.CreatedAtMs == 0 {
			entity.CreatedAtMs = now.UnixMilli()
		}
		entity.UpdatedAtMs = now.UnixMilli()
		return wrapMessage(entity), nil
	case *dashboardv1.ClawAgentThinkingDelta:
		entity := currentThinkingEntity(view, payload.GetMessageId())
		entity.MessageId = payload.GetMessageId()
		entity.RunId = payload.GetRunId()
		if payload.GetAccumulatedText() != "" {
			entity.Text = payload.GetAccumulatedText()
		} else {
			entity.Text += payload.GetChunk()
		}
		entity.Streaming = payload.GetStreaming()
		if entity.CreatedAtMs == 0 {
			entity.CreatedAtMs = now.UnixMilli()
		}
		entity.UpdatedAtMs = now.UnixMilli()
		return wrapThinking(entity), nil
	case *dashboardv1.ClawAgentThinkingFinished:
		entity := currentThinkingEntity(view, payload.GetMessageId())
		entity.MessageId = payload.GetMessageId()
		entity.RunId = payload.GetRunId()
		entity.Text = firstNonEmpty(payload.GetText(), entity.GetText())
		entity.Streaming = false
		if entity.CreatedAtMs == 0 {
			entity.CreatedAtMs = now.UnixMilli()
		}
		entity.UpdatedAtMs = now.UnixMilli()
		return wrapThinking(entity), nil
	case *dashboardv1.ClawToolExecutionStarted:
		entity := currentToolExecutionEntity(view, payload.GetToolCallId())
		entity.ToolCallId = payload.GetToolCallId()
		entity.RunId = payload.GetRunId()
		entity.ToolName = payload.GetToolName()
		entity.Input = payload.GetInput()
		entity.Status = "executing"
		if entity.StartedAtMs == 0 {
			entity.StartedAtMs = now.UnixMilli()
		}
		return wrapToolExecution(entity), nil
	case *dashboardv1.ClawToolExecutionUpdate:
		entity := currentToolExecutionEntity(view, payload.GetToolCallId())
		entity.ToolCallId = payload.GetToolCallId()
		entity.RunId = payload.GetRunId()
		if payload.GetAccumulatedOutput() != "" {
			entity.Result = payload.GetAccumulatedOutput()
		} else {
			entity.Result += payload.GetOutputDelta()
		}
		if entity.Status == "" {
			entity.Status = "executing"
		}
		return wrapToolExecution(entity), nil
	case *dashboardv1.ClawToolExecutionFinished:
		entity := currentToolExecutionEntity(view, payload.GetToolCallId())
		entity.ToolCallId = payload.GetToolCallId()
		entity.RunId = payload.GetRunId()
		entity.ToolName = firstNonEmpty(payload.GetToolName(), entity.GetToolName())
		entity.Result = firstNonEmpty(payload.GetResult(), entity.GetResult())
		entity.Status = firstNonEmpty(payload.GetStatus(), "completed")
		entity.DurationMs = payload.GetDurationMs()
		entity.FinishedAtMs = now.UnixMilli()
		return wrapToolExecution(entity), nil
	case *dashboardv1.ClawBashExecution:
		entity := &dashboardv1.ClawBashExecutionEntity{
			ExecutionId:  firstNonEmpty(payload.GetExecutionId(), stableID(payload.GetRunId(), payload.GetCommand(), payload.GetOutput())),
			RunId:        payload.GetRunId(),
			Command:      payload.GetCommand(),
			Output:       payload.GetOutput(),
			ExitCode:     payload.GetExitCode(),
			ExecutedAtMs: now.UnixMilli(),
		}
		return wrapBashExecution(entity), nil
	case *dashboardv1.ClawProcessOutput:
		messageID := stableID(payload.GetRunId(), "process", payload.GetSource())
		entity := currentMessageEntity(view, messageID)
		entity.MessageId = messageID
		entity.RunId = payload.GetRunId()
		entity.Role = firstNonEmpty(payload.GetSource(), "process")
		if entity.GetText() == "" {
			entity.Text = payload.GetLine()
		} else {
			entity.Text += "\n" + payload.GetLine()
		}
		entity.Streaming = true
		if entity.CreatedAtMs == 0 {
			entity.CreatedAtMs = now.UnixMilli()
		}
		entity.UpdatedAtMs = now.UnixMilli()
		return wrapMessage(entity), nil
	case *dashboardv1.ClawRawFrameEvent:
		entity := &dashboardv1.ClawRawFrameEntity{
			FrameId:      stableID(payload.GetRunId(), payload.GetFrameType(), payload.GetRawJson()),
			RunId:        payload.GetRunId(),
			FrameType:    payload.GetFrameType(),
			RawJson:      payload.GetRawJson(),
			ObservedAtMs: now.UnixMilli(),
		}
		return wrapRawFrame(entity), nil
	case *dashboardv1.ClawTurnStarted, *dashboardv1.ClawTurnFinished:
		return nil, nil
	default:
		if ev.Payload == nil {
			return nil, nil
		}
		return nil, fmt.Errorf("unsupported dashboard event payload %T for %q", ev.Payload, ev.Name)
	}
}

func wrapRun(entity *dashboardv1.ClawRunEntity) []ProjectedUpsert {
	entity = clone(entity)
	return []ProjectedUpsert{{
		Entity:  sessionstream.TimelineEntity{Kind: EntityClawRun, Id: entity.GetRunId(), Payload: clone(entity)},
		UIEvent: sessionstream.UIEvent{Name: UIClawRunUpsert, Payload: &dashboardv1.ClawRunUpsert{Run: clone(entity)}},
	}}
}

func wrapMessage(entity *dashboardv1.ClawMessageEntity) []ProjectedUpsert {
	entity = clone(entity)
	return []ProjectedUpsert{{
		Entity:  sessionstream.TimelineEntity{Kind: EntityClawMessage, Id: entity.GetMessageId(), Payload: clone(entity)},
		UIEvent: sessionstream.UIEvent{Name: UIClawMessageUpsert, Payload: &dashboardv1.ClawMessageUpsert{Message: clone(entity)}},
	}}
}

func wrapThinking(entity *dashboardv1.ClawThinkingEntity) []ProjectedUpsert {
	entity = clone(entity)
	return []ProjectedUpsert{{
		Entity:  sessionstream.TimelineEntity{Kind: EntityClawThinking, Id: entity.GetMessageId(), Payload: clone(entity)},
		UIEvent: sessionstream.UIEvent{Name: UIClawThinkingUpsert, Payload: &dashboardv1.ClawThinkingUpsert{Thinking: clone(entity)}},
	}}
}

func wrapToolExecution(entity *dashboardv1.ClawToolExecutionEntity) []ProjectedUpsert {
	entity = clone(entity)
	return []ProjectedUpsert{{
		Entity:  sessionstream.TimelineEntity{Kind: EntityClawToolExecution, Id: entity.GetToolCallId(), Payload: clone(entity)},
		UIEvent: sessionstream.UIEvent{Name: UIClawToolExecutionUpsert, Payload: &dashboardv1.ClawToolExecutionUpsert{ToolExecution: clone(entity)}},
	}}
}

func wrapBashExecution(entity *dashboardv1.ClawBashExecutionEntity) []ProjectedUpsert {
	entity = clone(entity)
	return []ProjectedUpsert{{
		Entity:  sessionstream.TimelineEntity{Kind: EntityClawBashExecution, Id: entity.GetExecutionId(), Payload: clone(entity)},
		UIEvent: sessionstream.UIEvent{Name: UIClawBashExecutionUpsert, Payload: &dashboardv1.ClawBashExecutionUpsert{BashExecution: clone(entity)}},
	}}
}

func wrapRawFrame(entity *dashboardv1.ClawRawFrameEntity) []ProjectedUpsert {
	entity = clone(entity)
	return []ProjectedUpsert{{
		Entity:  sessionstream.TimelineEntity{Kind: EntityClawRawFrame, Id: entity.GetFrameId(), Payload: clone(entity)},
		UIEvent: sessionstream.UIEvent{Name: UIClawRawFrameUpsert, Payload: &dashboardv1.ClawRawFrameUpsert{RawFrame: clone(entity)}},
	}}
}

func currentRunEntity(view sessionstream.TimelineView, id string) *dashboardv1.ClawRunEntity {
	return currentEntity[*dashboardv1.ClawRunEntity](view, EntityClawRun, id, &dashboardv1.ClawRunEntity{})
}

func currentMessageEntity(view sessionstream.TimelineView, id string) *dashboardv1.ClawMessageEntity {
	return currentEntity[*dashboardv1.ClawMessageEntity](view, EntityClawMessage, id, &dashboardv1.ClawMessageEntity{})
}

func currentThinkingEntity(view sessionstream.TimelineView, id string) *dashboardv1.ClawThinkingEntity {
	return currentEntity[*dashboardv1.ClawThinkingEntity](view, EntityClawThinking, id, &dashboardv1.ClawThinkingEntity{})
}

func currentToolExecutionEntity(view sessionstream.TimelineView, id string) *dashboardv1.ClawToolExecutionEntity {
	return currentEntity[*dashboardv1.ClawToolExecutionEntity](view, EntityClawToolExecution, id, &dashboardv1.ClawToolExecutionEntity{})
}

func currentEntity[T proto.Message](view sessionstream.TimelineView, kind string, id string, empty T) T {
	if view == nil || id == "" {
		return clone(empty)
	}
	entity, ok := view.Get(kind, id)
	if !ok || entity.Payload == nil {
		return clone(empty)
	}
	payload, ok := entity.Payload.(T)
	if !ok || any(payload) == nil {
		return clone(empty)
	}
	return clone(payload)
}

func clone[T proto.Message](msg T) T {
	if any(msg) == nil {
		return msg
	}
	return proto.Clone(msg).(T)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func firstInt64(values ...int64) int64 {
	for _, value := range values {
		if value != 0 {
			return value
		}
	}
	return 0
}

func stableID(parts ...string) string {
	h := sha256.New()
	for _, part := range parts {
		_, _ = h.Write([]byte(part))
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:24]
}
