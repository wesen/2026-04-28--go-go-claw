package pirpc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	ErrPromptTimeout               = errors.New("pi rpc prompt timed out")
	ErrProcessExitedBeforeAgentEnd = errors.New("pi rpc process exited before agent_end")
	ErrPromptRejected              = errors.New("pi rpc prompt rejected")
)

// Session is a managed pi RPC process that can accept one prompt at a time.
// It is intentionally domain-neutral: callers provide prompts and receive raw
// frames plus parsed tool results, while higher layers decide how to persist or
// normalize those results.
type Session struct {
	client  *RPCClient
	promptM sync.Mutex
	nextID  func(prefix string) string
}

type StartOptions struct {
	Command       string
	Args          []string
	StderrHandler func(string)
}

type PromptOptions struct {
	Timeout           time.Duration
	StreamingBehavior string
	CommandID         string
}

type PromptResult struct {
	CommandID     string          `json:"command_id"`
	Accepted      bool            `json:"accepted"`
	AssistantText string          `json:"assistant_text,omitempty"`
	ToolResults   []ToolResult    `json:"tool_results,omitempty"`
	Frames        []Frame         `json:"-"`
	AgentEnd      json.RawMessage `json:"agent_end,omitempty"`
	StartedAt     time.Time       `json:"started_at"`
	FinishedAt    time.Time       `json:"finished_at"`
	Elapsed       time.Duration   `json:"elapsed"`
}

type rpcResponse struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Command string          `json:"command"`
	Success bool            `json:"success"`
	Error   string          `json:"error"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func StartSession(ctx context.Context, opts StartOptions) (*Session, error) {
	name := strings.TrimSpace(opts.Command)
	if name == "" {
		name = "pi"
	}
	client := NewRPCClient(ctx, name, opts.Args...)
	client.SetStderrHandler(opts.StderrHandler)
	if err := client.Start(); err != nil {
		return nil, err
	}
	return &Session{client: client, nextID: defaultCommandID}, nil
}

func NewSessionFromClient(client *RPCClient) *Session {
	return &Session{client: client, nextID: defaultCommandID}
}

func (s *Session) Client() *RPCClient { return s.client }

func (s *Session) Send(cmd Command) error { return s.client.Send(cmd) }

func (s *Session) Close() error { return s.client.Kill() }

func (s *Session) CloseStdin() error { return s.client.CloseStdin() }

// PromptAndWait sends a prompt command and consumes RPC frames until agent_end.
// The method serializes prompt calls so one Session can be reused for managed
// multi-prompt workflows without interleaving two active agent turns.
func (s *Session) PromptAndWait(ctx context.Context, message string, opts PromptOptions) (PromptResult, error) {
	if s == nil || s.client == nil {
		return PromptResult{}, fmt.Errorf("pi rpc session is nil")
	}
	s.promptM.Lock()
	defer s.promptM.Unlock()

	if opts.Timeout <= 0 {
		opts.Timeout = 5 * time.Minute
	}
	cmdID := strings.TrimSpace(opts.CommandID)
	if cmdID == "" {
		cmdID = s.nextID("prompt")
	}
	cmd := PromptCommandWithStreamingBehavior(cmdID, message, opts.StreamingBehavior)
	if opts.StreamingBehavior == "" {
		cmd = PromptCommand(cmdID, message)
	}

	result := PromptResult{CommandID: cmdID, StartedAt: time.Now().UTC()}
	if err := s.client.Send(cmd); err != nil {
		return result, err
	}

	timer := time.NewTimer(opts.Timeout)
	defer timer.Stop()

	for {
		select {
		case frame := <-s.client.Frames():
			if frame.Raw == nil {
				continue
			}
			result.Frames = append(result.Frames, frame)
			if frame.IsResponse() {
				if resp, ok := parseResponse(frame.Raw); ok && resp.ID == cmdID && resp.Command == "prompt" {
					if !resp.Success {
						return finishPromptResult(result), fmt.Errorf("%w: %s", ErrPromptRejected, firstNonEmpty(resp.Error, resp.Message))
					}
					result.Accepted = true
				}
				continue
			}
			if text := ExtractAssistantText(frame); text != "" {
				result.AssistantText = text
			}
			if tool, ok := ParseToolResult(frame); ok {
				result.ToolResults = append(result.ToolResults, tool)
			}
			if frame.Type == "agent_end" {
				result.AgentEnd = append([]byte(nil), frame.Raw...)
				return finishPromptResult(result), nil
			}
		case err := <-s.client.Errors():
			if err != nil {
				return finishPromptResult(result), err
			}
		case <-s.client.Done():
			return finishPromptResult(result), ErrProcessExitedBeforeAgentEnd
		case <-timer.C:
			_ = s.client.Kill()
			return finishPromptResult(result), ErrPromptTimeout
		case <-ctx.Done():
			_ = s.client.Kill()
			return finishPromptResult(result), ctx.Err()
		}
	}
}

// ExtractAssistantText returns the accumulated assistant text from common pi
// message frames. It is best-effort; raw frames remain authoritative.
func ExtractAssistantText(frame Frame) string {
	if frame.Type != "message_update" && frame.Type != "message_end" {
		return ""
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(frame.Raw, &top); err != nil {
		return ""
	}
	raw := top["message"]
	if len(raw) == 0 {
		raw = frame.Raw
	}
	var msg struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(raw, &msg); err != nil {
		return ""
	}
	role := strings.ToLower(msg.Role)
	if role != "" && role != "assistant" {
		return ""
	}
	return textFromContent(msg.Content)
}

func textFromContent(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var plain string
	if err := json.Unmarshal(raw, &plain); err == nil {
		return plain
	}
	var blocks []map[string]any
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if typ, _ := block["type"].(string); typ != "" && typ != "text" {
			continue
		}
		if text, _ := block["text"].(string); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "")
}

func parseResponse(raw json.RawMessage) (rpcResponse, bool) {
	var resp rpcResponse
	if err := json.Unmarshal(raw, &resp); err != nil || resp.Type != "response" {
		return rpcResponse{}, false
	}
	return resp, true
}

func finishPromptResult(result PromptResult) PromptResult {
	result.FinishedAt = time.Now().UTC()
	result.Elapsed = result.FinishedAt.Sub(result.StartedAt)
	return result
}

func defaultCommandID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UTC().UnixNano())
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
