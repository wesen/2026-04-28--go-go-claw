package dashboard

import sessionstream "github.com/go-go-golems/sessionstream/pkg/sessionstream"

const (
	DashboardSessionID sessionstream.SessionId = "dashboard"
)

const (
	CommandStartRun    = "start_run"
	CommandStopRun     = "stop_run"
	CommandAbortRun    = "abort_run"
	CommandGetRunState = "get_run_state"
)

const (
	EventClawRunCreated            = "ClawRunCreated"
	EventClawRunStatusChanged      = "ClawRunStatusChanged"
	EventClawAgentStarted          = "ClawAgentStarted"
	EventClawAgentEnded            = "ClawAgentEnded"
	EventClawAgentTextDelta        = "ClawAgentTextDelta"
	EventClawAgentTextFinished     = "ClawAgentTextFinished"
	EventClawAgentThinkingDelta    = "ClawAgentThinkingDelta"
	EventClawAgentThinkingFinished = "ClawAgentThinkingFinished"
	EventClawToolExecutionStarted  = "ClawToolExecutionStarted"
	EventClawToolExecutionUpdate   = "ClawToolExecutionUpdate"
	EventClawToolExecutionFinished = "ClawToolExecutionFinished"
	EventClawTurnStarted           = "ClawTurnStarted"
	EventClawTurnFinished          = "ClawTurnFinished"
	EventClawBashExecution         = "ClawBashExecution"
	EventClawProcessOutput         = "ClawProcessOutput"
	EventClawRawFrame              = "ClawRawFrameEvent"
)

const (
	UIClawRunUpsert           = "ClawRunUpsert"
	UIClawMessageUpsert       = "ClawMessageUpsert"
	UIClawToolExecutionUpsert = "ClawToolExecutionUpsert"
	UIClawBashExecutionUpsert = "ClawBashExecutionUpsert"
	UIClawThinkingUpsert      = "ClawThinkingUpsert"
	UIClawRawFrameUpsert      = "ClawRawFrameUpsert"
	UIClawRunListChanged      = "ClawRunListChanged"
)

const (
	EntityClawRun           = "ClawRun"
	EntityClawMessage       = "ClawMessage"
	EntityClawToolExecution = "ClawToolExecution"
	EntityClawBashExecution = "ClawBashExecution"
	EntityClawThinking      = "ClawThinking"
	EntityClawRawFrame      = "ClawRawFrame"
)
