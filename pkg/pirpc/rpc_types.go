package pirpc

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

// Command is one JSONL command sent to pi RPC stdin.
//
// The struct intentionally includes the common command fields used by pi RPC,
// while Extra can carry command-specific fields not yet modeled here. MarshalJSON
// flattens Extra into the top-level object so callers can use new pi RPC fields
// before this package grows first-class helpers for them.
type Command struct {
	ID                string         `json:"id,omitempty"`
	Type              string         `json:"type"`
	Message           string         `json:"message,omitempty"`
	StreamingBehavior string         `json:"streamingBehavior,omitempty"`
	Provider          string         `json:"provider,omitempty"`
	ModelID           string         `json:"modelId,omitempty"`
	Level             string         `json:"level,omitempty"`
	ParentSession     string         `json:"parentSession,omitempty"`
	Images            []ImageContent `json:"images,omitempty"`
	Extra             map[string]any `json:"-"`
}

// ImageContent mirrors pi RPC image prompt payloads.
type ImageContent struct {
	Type     string `json:"type"`
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
}

func (c Command) MarshalJSON() ([]byte, error) {
	type alias Command
	m := map[string]any{}
	b, err := json.Marshal(alias(c))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	delete(m, "Extra")
	for k, v := range c.Extra {
		if k == "" || v == nil {
			continue
		}
		m[k] = v
	}
	return json.Marshal(m)
}

func PromptCommand(id, message string) Command {
	return Command{ID: id, Type: "prompt", Message: message}
}

func PromptCommandWithStreamingBehavior(id, message, behavior string) Command {
	return Command{ID: id, Type: "prompt", Message: message, StreamingBehavior: behavior}
}

func SteerCommand(id, message string) Command {
	return Command{ID: id, Type: "steer", Message: message}
}

func FollowUpCommand(id, message string) Command {
	return Command{ID: id, Type: "follow_up", Message: message}
}

func AbortCommand(id string) Command { return Command{ID: id, Type: "abort"} }

func NewSessionCommand(id string) Command { return Command{ID: id, Type: "new_session"} }

func NewSessionWithParentCommand(id, parentSession string) Command {
	return Command{ID: id, Type: "new_session", ParentSession: parentSession}
}

func GetStateCommand(id string) Command { return Command{ID: id, Type: "get_state"} }

func GetMessagesCommand(id string) Command { return Command{ID: id, Type: "get_messages"} }

func SetModelCommand(id, provider, modelID string) Command {
	return Command{ID: id, Type: "set_model", Provider: provider, ModelID: modelID}
}

func GetAvailableModelsCommand(id string) Command {
	return Command{ID: id, Type: "get_available_models"}
}

func SetThinkingLevelCommand(id, level string) Command {
	return Command{ID: id, Type: "set_thinking_level", Level: level}
}
