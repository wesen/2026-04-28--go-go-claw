package pirpc

import (
	"encoding/json"
	"strings"
)

// ToolResult is the structured payload from a pi tool_execution_end frame.
// Details preserves the machine-readable tool return details. RawFrame preserves
// the complete source frame for audit and future parser improvements.
type ToolResult struct {
	ToolCallID string          `json:"tool_call_id,omitempty"`
	ToolName   string          `json:"tool_name,omitempty"`
	Status     string          `json:"status,omitempty"`
	Output     string          `json:"output,omitempty"`
	Details    json.RawMessage `json:"details,omitempty"`
	RawFrame   json.RawMessage `json:"raw_frame"`
}

// ParseToolResult extracts a best-effort ToolResult from tool_execution_end.
// The pi RPC frame shape has evolved over time, so this parser checks common
// top-level fields and nested tool/execution/result objects while always
// returning the original frame as RawFrame.
func ParseToolResult(frame Frame) (ToolResult, bool) {
	if frame.Type != "tool_execution_end" || len(frame.Raw) == 0 {
		return ToolResult{}, false
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(frame.Raw, &top); err != nil {
		return ToolResult{RawFrame: frame.Raw}, true
	}
	result := ToolResult{
		ToolCallID: firstJSONText(top, "toolCallId", "tool_call_id", "callId", "id"),
		ToolName:   firstJSONText(top, "toolName", "tool_name", "name", "tool"),
		Status:     firstJSONText(top, "status"),
		Output:     firstJSONText(top, "output", "result", "content"),
		RawFrame:   append([]byte(nil), frame.Raw...),
	}
	for _, key := range []string{"details", "data"} {
		if raw := top[key]; len(raw) > 0 && string(raw) != "null" {
			result.Details = append([]byte(nil), raw...)
			break
		}
	}
	for _, key := range []string{"toolExecution", "tool_execution", "execution", "tool", "result"} {
		if len(top[key]) == 0 || string(top[key]) == "null" {
			continue
		}
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(top[key], &nested); err != nil {
			continue
		}
		if result.ToolCallID == "" {
			result.ToolCallID = firstJSONText(nested, "toolCallId", "tool_call_id", "callId", "id")
		}
		if result.ToolName == "" {
			result.ToolName = firstJSONText(nested, "toolName", "tool_name", "name", "tool")
		}
		if result.Status == "" {
			result.Status = firstJSONText(nested, "status")
		}
		if result.Output == "" {
			result.Output = firstJSONText(nested, "output", "result", "content")
		}
		if len(result.Details) == 0 {
			if raw := nested["details"]; len(raw) > 0 && string(raw) != "null" {
				result.Details = append([]byte(nil), raw...)
			}
		}
	}
	return result, true
}

func firstJSONText(m map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		raw := m[key]
		if len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			if strings.TrimSpace(s) != "" {
				return s
			}
			continue
		}
		var n json.Number
		if err := json.Unmarshal(raw, &n); err == nil {
			return n.String()
		}
	}
	return ""
}
