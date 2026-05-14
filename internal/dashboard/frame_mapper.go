package dashboard

import (
	"encoding/json"
	"fmt"
	"strings"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	pirpc "github.com/go-go-golems/claw-agent-runtime/internal/pi"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"google.golang.org/protobuf/proto"
)

// FrameMapOptions controls how raw pi RPC frames are translated to dashboard
// events. The default path keeps command response frames out of the timeline;
// callers can opt in for debugging.
type FrameMapOptions struct {
	IncludeResponseFrames bool
}

// DeltaCoalescer is the explicit boundary for future text/tool-output batching.
// The first implementation can use ImmediateCoalescer, but runtime wiring should
// depend on this interface rather than hard-coding one UI event per tiny chunk.
type DeltaCoalescer interface {
	MapFrame(runID string, frame pirpc.Frame) ([]sessionstream.Event, error)
	Flush(runID string) ([]sessionstream.Event, error)
}

// ImmediateCoalescer maps each frame immediately without batching. It exists to
// make the coalescing seam explicit while preserving simple phase-4 behavior.
type ImmediateCoalescer struct {
	Options FrameMapOptions
}

func (c ImmediateCoalescer) MapFrame(runID string, frame pirpc.Frame) ([]sessionstream.Event, error) {
	return MapRPCFrame(runID, frame, c.Options)
}

func (c ImmediateCoalescer) Flush(string) ([]sessionstream.Event, error) { return nil, nil }

// MapRPCFrame translates one pi RPC JSONL frame into zero or more typed
// sessionstream events. Unknown frame types become ClawRawFrameEvent so protocol
// additions are visible to operators instead of being silently dropped.
func MapRPCFrame(runID string, frame pirpc.Frame, opts FrameMapOptions) ([]sessionstream.Event, error) {
	runID = strings.TrimSpace(runID)
	if runID == "" {
		return nil, fmt.Errorf("run id is empty")
	}
	frameType := strings.TrimSpace(firstNonEmpty(frame.Type, rawString(frame.Raw, "type")))
	if frameType == "" {
		return rawFrame(runID, "unknown", frame.Raw), nil
	}
	if frameType == "response" && !opts.IncludeResponseFrames {
		return nil, nil
	}

	sid := sessionstream.SessionId(runID)
	switch frameType {
	case "agent_start":
		return []sessionstream.Event{{Name: EventClawAgentStarted, SessionId: sid, Payload: &dashboardv1.ClawAgentStarted{RunId: runID}}}, nil
	case "agent_end":
		status := firstNonEmpty(rawString(frame.Raw, "status"), "succeeded")
		return []sessionstream.Event{
			{Name: EventClawAgentEnded, SessionId: sid, Payload: &dashboardv1.ClawAgentEnded{RunId: runID, Status: status}},
			{Name: EventClawRunStatusChanged, SessionId: sid, Payload: &dashboardv1.ClawRunStatusChanged{RunId: runID, Status: status}},
		}, nil
	case "message_start":
		msg := parseMessageFrame(frame.Raw)
		messageID := rpcMessageID(runID, frameType, frame.ID, msg)
		role := firstNonEmpty(msg.Role, "assistant")
		return []sessionstream.Event{{Name: EventClawAgentTextDelta, SessionId: sid, Payload: &dashboardv1.ClawAgentTextDelta{RunId: runID, MessageId: messageID, Role: role, Streaming: true}}}, nil
	case "message_update":
		return mapMessageUpdate(runID, sid, frame)
	case "message_end":
		msg := parseMessageFrame(frame.Raw)
		messageID := rpcMessageID(runID, frameType, frame.ID, msg)
		role := firstNonEmpty(msg.Role, "assistant")
		text, thinking, bash := extractMessageContent(msg.Content)
		events := []sessionstream.Event{}
		if text != "" || thinking == "" {
			events = append(events, sessionstream.Event{Name: EventClawAgentTextFinished, SessionId: sid, Payload: &dashboardv1.ClawAgentTextFinished{RunId: runID, MessageId: messageID, Role: role, Text: text, FinishReason: rawString(frame.Raw, "finish_reason")}})
		}
		if thinking != "" {
			events = append(events, sessionstream.Event{Name: EventClawAgentThinkingFinished, SessionId: sid, Payload: &dashboardv1.ClawAgentThinkingFinished{RunId: runID, MessageId: messageID + ":thinking", Text: thinking}})
		}
		for _, b := range bash {
			events = append(events, sessionstream.Event{Name: EventClawBashExecution, SessionId: sid, Payload: b})
		}
		return events, nil
	case "tool_execution_start":
		tool := parseToolFrame(runID, frame)
		return []sessionstream.Event{{Name: EventClawToolExecutionStarted, SessionId: sid, Payload: &dashboardv1.ClawToolExecutionStarted{RunId: runID, ToolCallId: tool.ID, ToolName: tool.Name, Input: tool.Input}}}, nil
	case "tool_execution_update":
		tool := parseToolFrame(runID, frame)
		return []sessionstream.Event{{Name: EventClawToolExecutionUpdate, SessionId: sid, Payload: &dashboardv1.ClawToolExecutionUpdate{RunId: runID, ToolCallId: tool.ID, OutputDelta: tool.Output, AccumulatedOutput: tool.AccumulatedOutput}}}, nil
	case "tool_execution_end":
		tool := parseToolFrame(runID, frame)
		status := firstNonEmpty(tool.Status, "completed")
		return []sessionstream.Event{{Name: EventClawToolExecutionFinished, SessionId: sid, Payload: &dashboardv1.ClawToolExecutionFinished{RunId: runID, ToolCallId: tool.ID, ToolName: tool.Name, Result: firstNonEmpty(tool.Result, tool.Output), Status: status}}}, nil
	case "turn_start":
		return []sessionstream.Event{{Name: EventClawTurnStarted, SessionId: sid, Payload: &dashboardv1.ClawTurnStarted{RunId: runID, TurnId: firstNonEmpty(rawString(frame.Raw, "turn_id"), rawString(frame.Raw, "turnId"), frame.ID)}}}, nil
	case "turn_end":
		return []sessionstream.Event{{Name: EventClawTurnFinished, SessionId: sid, Payload: &dashboardv1.ClawTurnFinished{RunId: runID, TurnId: firstNonEmpty(rawString(frame.Raw, "turn_id"), rawString(frame.Raw, "turnId"), frame.ID)}}}, nil
	case "extension_ui_request":
		return nil, nil
	default:
		return rawFrame(runID, frameType, frame.Raw), nil
	}
}

type messageFrame struct {
	ID         string
	Role       string
	Content    json.RawMessage
	Command    string
	Output     string
	Summary    string
	ResponseID string
	Timestamp  string
	ToolCallID string
	ToolName   string
}

type toolFrame struct {
	ID                string
	Name              string
	Input             string
	Output            string
	AccumulatedOutput string
	Result            string
	Status            string
}

func mapMessageUpdate(runID string, sid sessionstream.SessionId, frame pirpc.Frame) ([]sessionstream.Event, error) {
	msg := parseMessageFrame(frame.Raw)
	messageID := rpcMessageID(runID, frame.Type, frame.ID, msg)
	role := firstNonEmpty(msg.Role, "assistant")
	if normalizedRole(role) == "toolresult" {
		return nil, nil
	}
	text, thinking, bashExecutions := extractMessageContent(msg.Content)
	if msg.Role == "bashExecution" {
		bashExecutions = append(bashExecutions, &dashboardv1.ClawBashExecution{RunId: runID, ExecutionId: messageID, Command: msg.Command, Output: msg.Output})
	}

	events := []sessionstream.Event{}
	if text != "" {
		events = append(events, sessionstream.Event{Name: EventClawAgentTextDelta, SessionId: sid, Payload: &dashboardv1.ClawAgentTextDelta{RunId: runID, MessageId: messageID, Role: role, AccumulatedText: text, Streaming: true}})
	}
	if thinking != "" {
		events = append(events, sessionstream.Event{Name: EventClawAgentThinkingDelta, SessionId: sid, Payload: &dashboardv1.ClawAgentThinkingDelta{RunId: runID, MessageId: messageID + ":thinking", AccumulatedText: thinking, Streaming: true}})
	}
	for _, bash := range bashExecutions {
		events = append(events, sessionstream.Event{Name: EventClawBashExecution, SessionId: sid, Payload: bash})
	}
	if len(events) == 0 {
		return rawFrame(runID, frame.Type, frame.Raw), nil
	}
	return events, nil
}

func normalizedRole(role string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, role))
}

func parseMessageFrame(raw json.RawMessage) messageFrame {
	var top map[string]json.RawMessage
	_ = json.Unmarshal(raw, &top)
	msgRaw := top["message"]
	if len(msgRaw) == 0 {
		msgRaw = raw
	}
	var msg struct {
		ID         string          `json:"id"`
		Role       string          `json:"role"`
		Content    json.RawMessage `json:"content"`
		Command    string          `json:"command"`
		Output     string          `json:"output"`
		Summary    string          `json:"summary"`
		ResponseID string          `json:"responseId"`
		Timestamp  string          `json:"timestamp"`
		ToolCallID string          `json:"toolCallId"`
		ToolName   string          `json:"toolName"`
	}
	_ = json.Unmarshal(msgRaw, &msg)
	return messageFrame{ID: msg.ID, Role: msg.Role, Content: msg.Content, Command: msg.Command, Output: msg.Output, Summary: msg.Summary, ResponseID: msg.ResponseID, Timestamp: msg.Timestamp, ToolCallID: msg.ToolCallID, ToolName: msg.ToolName}
}

func rpcMessageID(runID, frameType, frameID string, msg messageFrame) string {
	return firstNonEmpty(
		msg.ID,
		frameID,
		msg.ResponseID,
		msg.ToolCallID,
		stableID(runID, firstNonEmpty(msg.Role, "message"), msg.Timestamp),
		stableID(runID, frameType, string(msg.Content)),
	)
}

func extractMessageContent(raw json.RawMessage) (text string, thinking string, bash []*dashboardv1.ClawBashExecution) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", "", nil
	}
	var plain string
	if err := json.Unmarshal(raw, &plain); err == nil {
		return plain, "", nil
	}
	var blocks []map[string]any
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return string(raw), "", nil
	}
	texts := []string{}
	thoughts := []string{}
	for _, block := range blocks {
		typeName, _ := block["type"].(string)
		switch typeName {
		case "text":
			if v, _ := block["text"].(string); v != "" {
				texts = append(texts, v)
			}
		case "thinking":
			if v, _ := block["thinking"].(string); v != "" {
				thoughts = append(thoughts, v)
			}
		case "toolCall", "bashExecution":
			command := anyString(block, "command", "input")
			output := anyString(block, "output", "result")
			if command != "" || output != "" {
				bash = append(bash, &dashboardv1.ClawBashExecution{ExecutionId: anyString(block, "id", "toolCallId"), Command: command, Output: output})
			}
		}
	}
	return strings.Join(texts, ""), strings.Join(thoughts, ""), bash
}

func parseToolFrame(runID string, frame pirpc.Frame) toolFrame {
	var top map[string]any
	_ = json.Unmarshal(frame.Raw, &top)
	id := anyString(top, "tool_call_id", "toolCallId", "tool_call_id", "id")
	name := anyString(top, "tool_name", "toolName", "name")
	input := anyString(top, "input", "arguments", "args", "command")
	output := anyString(top, "output_delta", "outputDelta", "output", "partialResult")
	accumulated := anyString(top, "accumulated_output", "accumulatedOutput")
	result := anyString(top, "result", "partialResult")
	status := anyString(top, "status")
	if nested, ok := top["tool"].(map[string]any); ok {
		id = firstNonEmpty(id, anyString(nested, "tool_call_id", "toolCallId", "id"))
		name = firstNonEmpty(name, anyString(nested, "tool_name", "toolName", "name"))
		input = firstNonEmpty(input, anyString(nested, "input", "arguments", "args", "command"))
		output = firstNonEmpty(output, anyString(nested, "output_delta", "outputDelta", "output", "partialResult"))
		accumulated = firstNonEmpty(accumulated, anyString(nested, "accumulated_output", "accumulatedOutput"))
		result = firstNonEmpty(result, anyString(nested, "result"))
		status = firstNonEmpty(status, anyString(nested, "status"))
	}
	id = firstNonEmpty(id, frame.ID, stableID(runID, frame.Type, string(frame.Raw)))
	return toolFrame{ID: id, Name: name, Input: input, Output: output, AccumulatedOutput: accumulated, Result: result, Status: status}
}

func rawFrame(runID string, frameType string, raw json.RawMessage) []sessionstream.Event {
	return []sessionstream.Event{{
		Name:      EventClawRawFrame,
		SessionId: sessionstream.SessionId(runID),
		Payload:   &dashboardv1.ClawRawFrameEvent{RunId: runID, FrameType: frameType, RawJson: string(raw)},
	}}
}

func rawString(raw json.RawMessage, key string) string {
	var top map[string]any
	if err := json.Unmarshal(raw, &top); err != nil {
		return ""
	}
	return anyString(top, key)
}

func anyString(m map[string]any, keys ...string) string {
	for _, key := range keys {
		v, ok := m[key]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			if strings.TrimSpace(t) != "" {
				return t
			}
		case json.Number:
			return t.String()
		default:
			b, err := json.Marshal(t)
			if err == nil && string(b) != "null" {
				return string(b)
			}
		}
	}
	return ""
}

func eventPayloads(events []sessionstream.Event) []proto.Message {
	out := make([]proto.Message, 0, len(events))
	for _, event := range events {
		out = append(out, event.Payload)
	}
	return out
}
