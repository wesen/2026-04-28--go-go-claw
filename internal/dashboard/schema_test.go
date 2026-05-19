package dashboard

import (
	"testing"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestRegisterSchemas(t *testing.T) {
	reg := sessionstream.NewSchemaRegistry()
	require.NoError(t, RegisterSchemas(reg))

	commandNames := []string{CommandStartRun, CommandStopRun, CommandAbortRun, CommandGetRunState}
	for _, name := range commandNames {
		t.Run("command/"+name, func(t *testing.T) {
			msg, ok := reg.CommandSchema(name)
			require.True(t, ok)
			require.NotNil(t, msg)
		})
	}

	eventNames := []string{
		EventClawRunCreated,
		EventClawRunStatusChanged,
		EventClawAgentStarted,
		EventClawAgentEnded,
		EventClawAgentTextDelta,
		EventClawAgentTextFinished,
		EventClawAgentThinkingDelta,
		EventClawAgentThinkingFinished,
		EventClawToolExecutionStarted,
		EventClawToolExecutionUpdate,
		EventClawToolExecutionFinished,
		EventClawTurnStarted,
		EventClawTurnFinished,
		EventClawBashExecution,
		EventClawProcessOutput,
		EventClawRawFrame,
	}
	for _, name := range eventNames {
		t.Run("event/"+name, func(t *testing.T) {
			msg, ok := reg.EventSchema(name)
			require.True(t, ok)
			require.NotNil(t, msg)
		})
	}

	uiEventNames := []string{
		UIClawRunUpsert,
		UIClawMessageUpsert,
		UIClawToolExecutionUpsert,
		UIClawBashExecutionUpsert,
		UIClawThinkingUpsert,
		UIClawRawFrameUpsert,
		UIClawRunListChanged,
	}
	for _, name := range uiEventNames {
		t.Run("ui-event/"+name, func(t *testing.T) {
			msg, ok := reg.UIEventSchema(name)
			require.True(t, ok)
			require.NotNil(t, msg)
		})
	}

	entityNames := []string{
		EntityClawRun,
		EntityClawMessage,
		EntityClawToolExecution,
		EntityClawBashExecution,
		EntityClawThinking,
		EntityClawRawFrame,
	}
	for _, name := range entityNames {
		t.Run("entity/"+name, func(t *testing.T) {
			msg, ok := reg.TimelineEntitySchema(name)
			require.True(t, ok)
			require.NotNil(t, msg)
		})
	}
}

func TestRegisterSchemasRejectsNilRegistry(t *testing.T) {
	require.Error(t, RegisterSchemas(nil))
}

func TestNewSchemaRegistry(t *testing.T) {
	reg, err := NewSchemaRegistry()
	require.NoError(t, err)
	require.NotNil(t, reg)
}

func TestDecodeStartRunCommandJSON(t *testing.T) {
	reg, err := NewSchemaRegistry()
	require.NoError(t, err)

	msg, err := reg.DecodeCommandJSON(CommandStartRun, []byte(`{"runId":"run-1","inputDbPath":"input.db","piMode":"rpc"}`))
	require.NoError(t, err)

	cmd, ok := msg.(*dashboardv1.StartRunCommand)
	require.True(t, ok)
	require.Equal(t, "run-1", cmd.GetRunId())
	require.Equal(t, "input.db", cmd.GetInputDbPath())
	require.Equal(t, "rpc", cmd.GetPiMode())
}

func TestMarshalRegisteredProtoJSON(t *testing.T) {
	reg, err := NewSchemaRegistry()
	require.NoError(t, err)

	body, err := reg.MarshalProtoJSON(&dashboardv1.ClawRunUpsert{Run: &dashboardv1.ClawRunEntity{RunId: "run-1", Status: "running"}})
	require.NoError(t, err)
	require.JSONEq(t, `{"run":{"runId":"run-1","status":"running"}}`, string(body))
}

func TestSchemaRegistryReturnsClones(t *testing.T) {
	reg, err := NewSchemaRegistry()
	require.NoError(t, err)

	msg1, ok := reg.CommandSchema(CommandStartRun)
	require.True(t, ok)
	msg2, ok := reg.CommandSchema(CommandStartRun)
	require.True(t, ok)
	require.False(t, msg1 == msg2)
	require.True(t, proto.Equal(msg1, msg2))
}
