package dashboard

import (
	"fmt"

	dashboardv1 "github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1"
	sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"
)

// RegisterSchemas registers all protobuf payload types used by the claw
// dashboard sessionstream integration.
func RegisterSchemas(reg *sessionstream.SchemaRegistry) error {
	if reg == nil {
		return fmt.Errorf("schema registry is nil")
	}

	registrations := []struct {
		kind string
		name string
		fn   func(string) error
	}{
		{kind: "command", name: CommandStartRun, fn: func(name string) error { return reg.RegisterCommand(name, &dashboardv1.StartRunCommand{}) }},
		{kind: "command", name: CommandStopRun, fn: func(name string) error { return reg.RegisterCommand(name, &dashboardv1.StopRunCommand{}) }},
		{kind: "command", name: CommandAbortRun, fn: func(name string) error { return reg.RegisterCommand(name, &dashboardv1.AbortRunCommand{}) }},
		{kind: "command", name: CommandGetRunState, fn: func(name string) error { return reg.RegisterCommand(name, &dashboardv1.GetRunStateCommand{}) }},

		{kind: "event", name: EventClawRunCreated, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawRunCreated{}) }},
		{kind: "event", name: EventClawRunStatusChanged, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawRunStatusChanged{}) }},
		{kind: "event", name: EventClawAgentStarted, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawAgentStarted{}) }},
		{kind: "event", name: EventClawAgentEnded, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawAgentEnded{}) }},
		{kind: "event", name: EventClawAgentTextDelta, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawAgentTextDelta{}) }},
		{kind: "event", name: EventClawAgentTextFinished, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawAgentTextFinished{}) }},
		{kind: "event", name: EventClawAgentThinkingDelta, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawAgentThinkingDelta{}) }},
		{kind: "event", name: EventClawAgentThinkingFinished, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawAgentThinkingFinished{}) }},
		{kind: "event", name: EventClawToolExecutionStarted, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawToolExecutionStarted{}) }},
		{kind: "event", name: EventClawToolExecutionUpdate, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawToolExecutionUpdate{}) }},
		{kind: "event", name: EventClawToolExecutionFinished, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawToolExecutionFinished{}) }},
		{kind: "event", name: EventClawTurnStarted, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawTurnStarted{}) }},
		{kind: "event", name: EventClawTurnFinished, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawTurnFinished{}) }},
		{kind: "event", name: EventClawBashExecution, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawBashExecution{}) }},
		{kind: "event", name: EventClawProcessOutput, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawProcessOutput{}) }},
		{kind: "event", name: EventClawRawFrame, fn: func(name string) error { return reg.RegisterEvent(name, &dashboardv1.ClawRawFrameEvent{}) }},

		{kind: "ui event", name: UIClawRunUpsert, fn: func(name string) error { return reg.RegisterUIEvent(name, &dashboardv1.ClawRunUpsert{}) }},
		{kind: "ui event", name: UIClawMessageUpsert, fn: func(name string) error { return reg.RegisterUIEvent(name, &dashboardv1.ClawMessageUpsert{}) }},
		{kind: "ui event", name: UIClawToolExecutionUpsert, fn: func(name string) error { return reg.RegisterUIEvent(name, &dashboardv1.ClawToolExecutionUpsert{}) }},
		{kind: "ui event", name: UIClawBashExecutionUpsert, fn: func(name string) error { return reg.RegisterUIEvent(name, &dashboardv1.ClawBashExecutionUpsert{}) }},
		{kind: "ui event", name: UIClawThinkingUpsert, fn: func(name string) error { return reg.RegisterUIEvent(name, &dashboardv1.ClawThinkingUpsert{}) }},
		{kind: "ui event", name: UIClawRawFrameUpsert, fn: func(name string) error { return reg.RegisterUIEvent(name, &dashboardv1.ClawRawFrameUpsert{}) }},
		{kind: "ui event", name: UIClawRunListChanged, fn: func(name string) error { return reg.RegisterUIEvent(name, &dashboardv1.ClawRunListChanged{}) }},

		{kind: "entity", name: EntityClawRun, fn: func(name string) error { return reg.RegisterTimelineEntity(name, &dashboardv1.ClawRunEntity{}) }},
		{kind: "entity", name: EntityClawMessage, fn: func(name string) error { return reg.RegisterTimelineEntity(name, &dashboardv1.ClawMessageEntity{}) }},
		{kind: "entity", name: EntityClawToolExecution, fn: func(name string) error {
			return reg.RegisterTimelineEntity(name, &dashboardv1.ClawToolExecutionEntity{})
		}},
		{kind: "entity", name: EntityClawBashExecution, fn: func(name string) error {
			return reg.RegisterTimelineEntity(name, &dashboardv1.ClawBashExecutionEntity{})
		}},
		{kind: "entity", name: EntityClawThinking, fn: func(name string) error { return reg.RegisterTimelineEntity(name, &dashboardv1.ClawThinkingEntity{}) }},
		{kind: "entity", name: EntityClawRawFrame, fn: func(name string) error { return reg.RegisterTimelineEntity(name, &dashboardv1.ClawRawFrameEntity{}) }},
	}

	for _, registration := range registrations {
		if err := registration.fn(registration.name); err != nil {
			return fmt.Errorf("register %s %q: %w", registration.kind, registration.name, err)
		}
	}
	return nil
}

// NewSchemaRegistry creates a populated schema registry for the dashboard.
func NewSchemaRegistry() (*sessionstream.SchemaRegistry, error) {
	reg := sessionstream.NewSchemaRegistry()
	if err := RegisterSchemas(reg); err != nil {
		return nil, err
	}
	return reg, nil
}
