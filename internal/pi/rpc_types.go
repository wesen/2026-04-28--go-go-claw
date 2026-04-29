package pi

import "encoding/json"

// Frame is one JSONL frame emitted by pi RPC mode.
//
// RPC stdout emits two broad classes of frames:
//   - responses: {"type":"response", "id":"...", "command":"...", ...}
//   - events:    {"type":"message_update", ...}, {"type":"agent_end", ...}, etc.
//
// Keep Raw so higher layers can persist the exact pi frame even when this
// package only understands a few common discriminator fields.
type Frame struct {
	Type    string          `json:"type"`
	ID      string          `json:"id,omitempty"`
	Command string          `json:"command,omitempty"`
	Raw     json.RawMessage `json:"-"`
}

func (f Frame) IsResponse() bool { return f.Type == "response" }

type Command struct {
	ID                string `json:"id,omitempty"`
	Type              string `json:"type"`
	Message           string `json:"message,omitempty"`
	StreamingBehavior string `json:"streamingBehavior,omitempty"`
	Provider          string `json:"provider,omitempty"`
	ModelID           string `json:"modelId,omitempty"`
	Level             string `json:"level,omitempty"`
}

func PromptCommand(id, message string) Command {
	return Command{ID: id, Type: "prompt", Message: message}
}
func AbortCommand(id string) Command    { return Command{ID: id, Type: "abort"} }
func GetStateCommand(id string) Command { return Command{ID: id, Type: "get_state"} }
