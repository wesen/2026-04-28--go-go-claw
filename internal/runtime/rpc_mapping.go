package runtime

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/go-go-golems/claw-agent-runtime/internal/store"
)

type rpcMessageFrame struct {
	Timestamp string          `json:"timestamp"`
	Message   json.RawMessage `json:"message"`
}

type rpcAgentEndFrame struct {
	Messages []json.RawMessage `json:"messages"`
}

type piMessage struct {
	Role       string          `json:"role"`
	Content    json.RawMessage `json:"content"`
	ToolName   string          `json:"toolName"`
	ToolCallID string          `json:"toolCallId"`
	Timestamp  int64           `json:"timestamp"`
	Command    string          `json:"command"`
	Output     string          `json:"output"`
	Summary    string          `json:"summary"`
}

func messageFromFrame(runID string, raw json.RawMessage) (store.Message, bool) {
	var f rpcMessageFrame
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Message) == 0 {
		return store.Message{}, false
	}
	m, ok := messageFromRaw(runID, f.Message)
	if !ok {
		return store.Message{}, false
	}
	if f.Timestamp != "" {
		if ts, err := time.Parse(time.RFC3339Nano, f.Timestamp); err == nil {
			m.TS = ts
		}
	}
	return m, true
}

func messagesFromAgentEnd(runID string, raw json.RawMessage) []store.Message {
	var f rpcAgentEndFrame
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil
	}
	out := make([]store.Message, 0, len(f.Messages))
	for _, rawMsg := range f.Messages {
		if m, ok := messageFromRaw(runID, rawMsg); ok {
			out = append(out, m)
		}
	}
	return out
}

func messageFromRaw(runID string, raw json.RawMessage) (store.Message, bool) {
	var msg piMessage
	if err := json.Unmarshal(raw, &msg); err != nil || msg.Role == "" {
		return store.Message{}, false
	}
	content := extractPiMessageContent(msg)
	if strings.TrimSpace(content) == "" {
		return store.Message{}, false
	}
	ts := time.Now().UTC()
	if msg.Timestamp > 0 {
		ts = time.UnixMilli(msg.Timestamp).UTC()
	}
	return store.Message{RunID: runID, TS: ts, Role: msg.Role, Content: content, RawJSON: raw}, true
}

func extractPiMessageContent(m piMessage) string {
	switch m.Role {
	case "bashExecution":
		return "$ " + m.Command + "\n" + m.Output
	case "branchSummary", "compactionSummary":
		return m.Summary
	}
	if len(m.Content) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(m.Content, &text); err == nil {
		return text
	}
	var blocks []map[string]any
	if err := json.Unmarshal(m.Content, &blocks); err == nil {
		parts := []string{}
		for _, b := range blocks {
			t, _ := b["type"].(string)
			switch t {
			case "text":
				if v, _ := b["text"].(string); v != "" {
					parts = append(parts, v)
				}
			case "thinking":
				if v, _ := b["thinking"].(string); v != "" {
					parts = append(parts, "[thinking] "+v)
				}
			case "toolCall":
				if n, _ := b["name"].(string); n != "" {
					parts = append(parts, "[tool call] "+n)
				}
			}
		}
		return strings.Join(parts, "\n\n")
	}
	return string(m.Content)
}
