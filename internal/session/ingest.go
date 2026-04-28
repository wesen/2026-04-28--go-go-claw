package session

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/go-go-golems/claw-agent-runtime/internal/store"
)

type entry struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	ParentID  string          `json:"parentId"`
	Timestamp string          `json:"timestamp"`
	Message   json.RawMessage `json:"message"`
}

type message struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
	Command string          `json:"command"`
	Output  string          `json:"output"`
	Summary string          `json:"summary"`
}

func IngestFile(ctx context.Context, st *store.Store, runID, path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	count := 0
	s := bufio.NewScanner(f)
	buf := make([]byte, 0, 1024*1024)
	s.Buffer(buf, 16*1024*1024)
	for s.Scan() {
		line := s.Bytes()
		var e entry
		if err := json.Unmarshal(line, &e); err != nil || e.Type != "message" {
			continue
		}
		var msg message
		if err := json.Unmarshal(e.Message, &msg); err != nil {
			continue
		}
		content := extractContent(msg)
		if strings.TrimSpace(content) == "" {
			continue
		}
		ts := time.Now().UTC()
		if e.Timestamp != "" {
			if parsed, err := time.Parse(time.RFC3339Nano, e.Timestamp); err == nil {
				ts = parsed
			}
		}
		if err := st.AddMessage(ctx, store.Message{RunID: runID, SessionEntryID: e.ID, ParentEntryID: e.ParentID, TS: ts, Role: msg.Role, Content: content, RawJSON: append([]byte(nil), line...)}); err != nil {
			return count, err
		}
		count++
	}
	return count, s.Err()
}

func extractContent(m message) string {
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
