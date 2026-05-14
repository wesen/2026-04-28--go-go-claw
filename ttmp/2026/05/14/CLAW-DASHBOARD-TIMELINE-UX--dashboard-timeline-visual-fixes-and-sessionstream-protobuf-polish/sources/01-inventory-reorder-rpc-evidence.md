---
Title: Inventory reorder RPC evidence
Ticket: CLAW-DASHBOARD-TIMELINE-UX
Status: active
Topics:
  - dashboard
  - protobuf
  - sessionstream
  - ux
DocType: reference
Intent: short-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Evidence from the inventory reorder RPC run used to design timeline ordering and tool-call grouping fixes."
LastUpdated: 2026-05-14T16:40:00-04:00
WhatFor: "Use this as a compact source sample for the timeline UX guide and future implementation tests."
WhenToUse: "When validating tool argument extraction and interleaved RPC event ordering."
---

# Inventory reorder RPC evidence

Run id:

```text
inventory-reorder-v1-20260514T194913.819471434
```

Artifacts path:

```text
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/.claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/
```

The detailed RPC event stream for this run is in `output.db`, table `rpc_events`, not in `session.jsonl`.

Schema:

```sql
CREATE TABLE rpc_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  run_id TEXT NOT NULL,
  ts TEXT NOT NULL,
  event_type TEXT NOT NULL,
  correlation_id TEXT,
  raw_json TEXT NOT NULL,
  FOREIGN KEY(run_id) REFERENCES runs(id)
);
```

Observed counts:

| event_type | count |
|---|---:|
| message_update | 1264 |
| extension_ui_request | 818 |
| tool_execution_update | 24 |
| message_start | 21 |
| message_end | 21 |
| tool_execution_start | 13 |
| tool_execution_end | 13 |
| turn_start | 7 |
| turn_end | 7 |
| response | 1 |
| agent_start | 1 |
| agent_end | 1 |

Representative tool start frame:

```json
{"type":"tool_execution_start","toolCallId":"call_82de7468bccc42f29dd7d692","toolName":"bash","args":{"command":"sqlite3 /data/input.db \".schema\""}}
```

Representative tool end frame:

```json
{"type":"tool_execution_end","toolCallId":"call_82de7468bccc42f29dd7d692","toolName":"bash","result":{"content":[{"type":"text","text":"CREATE TABLE IF NOT EXISTS ..."}]},"isError":false}
```

Key inference: the backend mapper must read `args` when constructing `ClawToolExecutionStarted.input`, and the frontend must keep the resulting `ClawToolExecutionEntity` positioned by the first event/order for its `toolCallId` while allowing subsequent updates to change the card contents.
