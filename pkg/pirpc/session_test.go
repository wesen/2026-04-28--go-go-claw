package pirpc

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestPromptAndWaitCollectsAssistantTextAndToolDetails(t *testing.T) {
	ctx := context.Background()
	script := `read line
printf '%s\n' '{"id":"prompt-1","type":"response","command":"prompt","success":true}'
printf '%s\n' '{"type":"message_update","message":{"role":"assistant","content":"working"}}'
printf '%s\n' '{"type":"tool_execution_end","id":"tool-1","toolName":"classify_therapist_v2","status":"completed","details":{"provider_id":18,"medicaid":{"value":"yes"}}}'
printf '%s\n' '{"type":"agent_end","status":"succeeded"}'
sleep 1
`
	sess, err := StartSession(ctx, StartOptions{Command: "bash", Args: []string{"-c", script}})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	defer sess.Close()

	result, err := sess.PromptAndWait(ctx, "classify provider", PromptOptions{CommandID: "prompt-1", Timeout: time.Second})
	if err != nil {
		t.Fatalf("PromptAndWait: %v", err)
	}
	if !result.Accepted {
		t.Fatalf("expected prompt accepted")
	}
	if result.AssistantText != "working" {
		t.Fatalf("assistant text = %q", result.AssistantText)
	}
	if len(result.ToolResults) != 1 {
		t.Fatalf("tool results = %d", len(result.ToolResults))
	}
	tool := result.ToolResults[0]
	if tool.ToolName != "classify_therapist_v2" || tool.ToolCallID != "tool-1" {
		t.Fatalf("unexpected tool result: %+v", tool)
	}
	var details struct {
		ProviderID int `json:"provider_id"`
		Medicaid   struct {
			Value string `json:"value"`
		} `json:"medicaid"`
	}
	if err := json.Unmarshal(tool.Details, &details); err != nil {
		t.Fatalf("unmarshal details: %v", err)
	}
	if details.ProviderID != 18 || details.Medicaid.Value != "yes" {
		t.Fatalf("unexpected details: %+v", details)
	}
	if len(result.Frames) != 4 {
		t.Fatalf("frames = %d", len(result.Frames))
	}
	if len(result.AgentEnd) == 0 {
		t.Fatalf("missing agent_end raw frame")
	}
}

func TestPromptAndWaitCanReuseSessionForMultiplePrompts(t *testing.T) {
	ctx := context.Background()
	script := `read line
printf '%s\n' '{"id":"prompt-1","type":"response","command":"prompt","success":true}'
printf '%s\n' '{"type":"agent_end","status":"succeeded"}'
read line
printf '%s\n' '{"id":"prompt-2","type":"response","command":"prompt","success":true}'
printf '%s\n' '{"type":"tool_execution_end","id":"tool-2","toolName":"classify","details":{"provider_id":20}}'
printf '%s\n' '{"type":"agent_end","status":"succeeded"}'
sleep 1
`
	sess, err := StartSession(ctx, StartOptions{Command: "bash", Args: []string{"-c", script}})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	defer sess.Close()

	if _, err := sess.PromptAndWait(ctx, "first", PromptOptions{CommandID: "prompt-1", Timeout: time.Second}); err != nil {
		t.Fatalf("first PromptAndWait: %v", err)
	}
	second, err := sess.PromptAndWait(ctx, "second", PromptOptions{CommandID: "prompt-2", Timeout: time.Second})
	if err != nil {
		t.Fatalf("second PromptAndWait: %v", err)
	}
	if len(second.ToolResults) != 1 || second.ToolResults[0].ToolCallID != "tool-2" {
		t.Fatalf("unexpected second result: %+v", second.ToolResults)
	}
}

func TestPromptAndWaitRejectedPrompt(t *testing.T) {
	ctx := context.Background()
	script := `read line
printf '%s\n' '{"id":"prompt-1","type":"response","command":"prompt","success":false,"error":"already streaming"}'
sleep 1
`
	sess, err := StartSession(ctx, StartOptions{Command: "bash", Args: []string{"-c", script}})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	defer sess.Close()

	_, err = sess.PromptAndWait(ctx, "first", PromptOptions{CommandID: "prompt-1", Timeout: time.Second})
	if !errors.Is(err, ErrPromptRejected) {
		t.Fatalf("expected ErrPromptRejected, got %v", err)
	}
}

func TestPromptAndWaitTimeout(t *testing.T) {
	ctx := context.Background()
	script := `read line
sleep 2
`
	sess, err := StartSession(ctx, StartOptions{Command: "bash", Args: []string{"-c", script}})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	defer sess.Close()

	_, err = sess.PromptAndWait(ctx, "first", PromptOptions{CommandID: "prompt-1", Timeout: 20 * time.Millisecond})
	if !errors.Is(err, ErrPromptTimeout) {
		t.Fatalf("expected ErrPromptTimeout, got %v", err)
	}
}

func TestParseToolResultNestedDetails(t *testing.T) {
	frame := Frame{Type: "tool_execution_end", Raw: json.RawMessage(`{"type":"tool_execution_end","toolExecution":{"toolCallId":"abc","name":"extract","details":{"ok":true}}}`)}
	tool, ok := ParseToolResult(frame)
	if !ok {
		t.Fatalf("expected tool result")
	}
	if tool.ToolCallID != "abc" || tool.ToolName != "extract" {
		t.Fatalf("unexpected tool metadata: %+v", tool)
	}
	if string(tool.Details) != `{"ok":true}` {
		t.Fatalf("details = %s", tool.Details)
	}
}
