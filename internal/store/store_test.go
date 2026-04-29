package store

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestRPCEventsRoundTrip(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "out.db")
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.Init(ctx); err != nil {
		t.Fatal(err)
	}
	run := Run{ID: "run_test", InputDBPath: "in.db", OutputDBPath: path, AgentImage: "image", Status: "running"}
	if err := st.InsertRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	raw := json.RawMessage(`{"type":"agent_start"}`)
	if err := st.AddRPCEvent(ctx, RPCEvent{RunID: run.ID, EventType: "agent_start", RawJSON: raw}); err != nil {
		t.Fatal(err)
	}
	events, err := st.ListRPCEvents(ctx, run.ID, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("expected one event, got %d", len(events))
	}
	if events[0].EventType != "agent_start" {
		t.Fatalf("unexpected type %q", events[0].EventType)
	}
	if string(events[0].RawJSON) != string(raw) {
		t.Fatalf("unexpected raw %s", events[0].RawJSON)
	}
}
