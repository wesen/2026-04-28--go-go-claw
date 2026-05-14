package dashboard

import (
	"encoding/json"
	"testing"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	pirpc "github.com/go-go-golems/claw-agent-runtime/internal/pi"
	"github.com/stretchr/testify/require"
)

func TestMapRPCFrameAgentLifecycle(t *testing.T) {
	start := frame(`{"type":"agent_start"}`)
	events, err := MapRPCFrame("run-1", start, FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, EventClawAgentStarted, events[0].Name)
	requirePayload[*dashboardv1.ClawAgentStarted](t, events[0].Payload)

	end := frame(`{"type":"agent_end","status":"succeeded"}`)
	events, err = MapRPCFrame("run-1", end, FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, EventClawAgentEnded, events[0].Name)
	require.Equal(t, EventClawRunStatusChanged, events[1].Name)
	status := requirePayload[*dashboardv1.ClawRunStatusChanged](t, events[1].Payload)
	require.Equal(t, "succeeded", status.GetStatus())
}

func TestMapRPCFrameMessageUpdateStringContent(t *testing.T) {
	events, err := MapRPCFrame("run-1", frame(`{"type":"message_update","id":"msg-1","message":{"role":"assistant","content":"hello"}}`), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, EventClawAgentTextDelta, events[0].Name)
	payload := requirePayload[*dashboardv1.ClawAgentTextDelta](t, events[0].Payload)
	require.Equal(t, "msg-1", payload.GetMessageId())
	require.Equal(t, "assistant", payload.GetRole())
	require.Equal(t, "hello", payload.GetAccumulatedText())
	require.True(t, payload.GetStreaming())
}

func TestMapRPCFrameMessageUpdateContentBlocks(t *testing.T) {
	raw := `{"type":"message_update","id":"msg-1","message":{"role":"assistant","content":[{"type":"text","text":"hello "},{"type":"thinking","thinking":"plan"},{"type":"text","text":"world"}]}}`
	events, err := MapRPCFrame("run-1", frame(raw), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 2)

	text := requirePayload[*dashboardv1.ClawAgentTextDelta](t, events[0].Payload)
	require.Equal(t, "hello world", text.GetAccumulatedText())
	thinking := requirePayload[*dashboardv1.ClawAgentThinkingDelta](t, events[1].Payload)
	require.Equal(t, "plan", thinking.GetAccumulatedText())
	require.Equal(t, "msg-1:thinking", thinking.GetMessageId())
}

func TestMapRPCFrameMessageUpdateUsesResponseIDAndAccumulatedPartial(t *testing.T) {
	raw := `{"type":"message_update","assistantMessageEvent":{"type":"thinking_delta","delta":" more","partial":{"role":"assistant","content":[{"type":"thinking","thinking":"plan more"}],"responseId":"resp-1"}},"message":{"role":"assistant","content":[{"type":"thinking","thinking":"plan more"}],"responseId":"resp-1"}}`
	events, err := MapRPCFrame("run-1", frame(raw), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 1)

	thinking := requirePayload[*dashboardv1.ClawAgentThinkingDelta](t, events[0].Payload)
	require.Equal(t, "resp-1:thinking", thinking.GetMessageId())
	require.Equal(t, "plan more", thinking.GetAccumulatedText())
	require.Empty(t, thinking.GetChunk())
}

func TestMapRPCFrameMessageUpdateBashExecutionRole(t *testing.T) {
	raw := `{"type":"message_update","id":"bash-1","message":{"role":"bashExecution","command":"ls","output":"file\n"}}`
	events, err := MapRPCFrame("run-1", frame(raw), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, EventClawBashExecution, events[0].Name)
	bash := requirePayload[*dashboardv1.ClawBashExecution](t, events[0].Payload)
	require.Equal(t, "bash-1", bash.GetExecutionId())
	require.Equal(t, "ls", bash.GetCommand())
	require.Equal(t, "file\n", bash.GetOutput())
}

func TestMapRPCFrameMessageEnd(t *testing.T) {
	raw := `{"type":"message_end","id":"msg-1","finish_reason":"stop","message":{"role":"assistant","content":"done"}}`
	events, err := MapRPCFrame("run-1", frame(raw), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, EventClawAgentTextFinished, events[0].Name)
	payload := requirePayload[*dashboardv1.ClawAgentTextFinished](t, events[0].Payload)
	require.Equal(t, "done", payload.GetText())
	require.Equal(t, "stop", payload.GetFinishReason())
}

func TestMapRPCFrameToolLifecycle(t *testing.T) {
	start, err := MapRPCFrame("run-1", frame(`{"type":"tool_execution_start","toolCallId":"tool-1","toolName":"bash","input":"ls"}`), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, start, 1)
	startPayload := requirePayload[*dashboardv1.ClawToolExecutionStarted](t, start[0].Payload)
	require.Equal(t, "tool-1", startPayload.GetToolCallId())
	require.Equal(t, "bash", startPayload.GetToolName())
	require.Equal(t, "ls", startPayload.GetInput())

	update, err := MapRPCFrame("run-1", frame(`{"type":"tool_execution_update","toolCallId":"tool-1","outputDelta":"file\n"}`), FrameMapOptions{})
	require.NoError(t, err)
	updatePayload := requirePayload[*dashboardv1.ClawToolExecutionUpdate](t, update[0].Payload)
	require.Equal(t, "file\n", updatePayload.GetOutputDelta())

	end, err := MapRPCFrame("run-1", frame(`{"type":"tool_execution_end","toolCallId":"tool-1","toolName":"bash","result":"ok","status":"completed"}`), FrameMapOptions{})
	require.NoError(t, err)
	endPayload := requirePayload[*dashboardv1.ClawToolExecutionFinished](t, end[0].Payload)
	require.Equal(t, "completed", endPayload.GetStatus())
	require.Equal(t, "ok", endPayload.GetResult())
}

func TestMapRPCFrameToolStartUsesArgsObject(t *testing.T) {
	start, err := MapRPCFrame("run-1", frame(`{"type":"tool_execution_start","toolCallId":"call-1","toolName":"bash","args":{"command":"sqlite3 /data/input.db \".schema\""}}`), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, start, 1)
	payload := requirePayload[*dashboardv1.ClawToolExecutionStarted](t, start[0].Payload)
	require.Equal(t, "call-1", payload.GetToolCallId())
	require.Equal(t, "bash", payload.GetToolName())
	require.Contains(t, payload.GetInput(), "sqlite3 /data/input.db")
}

func TestMapRPCFrameExtensionUIRequestIsIgnored(t *testing.T) {
	events, err := MapRPCFrame("run-1", frame(`{"type":"extension_ui_request","method":"setWidget"}`), FrameMapOptions{})
	require.NoError(t, err)
	require.Empty(t, events)
}

func TestMapRPCFrameUnknownFallsBackToRaw(t *testing.T) {
	events, err := MapRPCFrame("run-1", frame(`{"type":"future_event","x":1}`), FrameMapOptions{})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, EventClawRawFrame, events[0].Name)
	raw := requirePayload[*dashboardv1.ClawRawFrameEvent](t, events[0].Payload)
	require.Equal(t, "future_event", raw.GetFrameType())
	require.Contains(t, raw.GetRawJson(), "future_event")
}

func TestMapRPCFrameResponseSkippedByDefaultAndIncludedInDebug(t *testing.T) {
	events, err := MapRPCFrame("run-1", frame(`{"type":"response","id":"cmd-1","command":"prompt"}`), FrameMapOptions{})
	require.NoError(t, err)
	require.Empty(t, events)

	events, err = MapRPCFrame("run-1", frame(`{"type":"response","id":"cmd-1","command":"prompt"}`), FrameMapOptions{IncludeResponseFrames: true})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, EventClawRawFrame, events[0].Name)
}

func TestImmediateCoalescer(t *testing.T) {
	coalescer := ImmediateCoalescer{}
	events, err := coalescer.MapFrame("run-1", frame(`{"type":"agent_start"}`))
	require.NoError(t, err)
	require.Len(t, events, 1)
	flushed, err := coalescer.Flush("run-1")
	require.NoError(t, err)
	require.Empty(t, flushed)
}

func TestMapRPCFrameRequiresRunID(t *testing.T) {
	_, err := MapRPCFrame("", frame(`{"type":"agent_start"}`), FrameMapOptions{})
	require.Error(t, err)
}

func frame(raw string) pirpc.Frame {
	var f pirpc.Frame
	require.NoError(&panicTestingT{}, json.Unmarshal([]byte(raw), &f))
	f.Raw = json.RawMessage(raw)
	return f
}

type panicTestingT struct{}

func (p *panicTestingT) Errorf(format string, args ...interface{}) {
	panic("json fixture parse failed")
}
func (p *panicTestingT) FailNow() { panic("json fixture parse failed") }
