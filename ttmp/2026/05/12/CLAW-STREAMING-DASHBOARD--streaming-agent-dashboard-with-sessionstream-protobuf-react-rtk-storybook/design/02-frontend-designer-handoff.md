---
Title: Frontend Designer Handoff
Ticket: CLAW-STREAMING-DASHBOARD
Status: active
Topics:
    - sessionstream
    - protobuf
    - react
    - rtk-query
    - storybook
    - streaming
    - dashboard
    - os-core
DocType: design
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../sessionstream/pkg/sessionstream/transport/ws/server.go
      Note: WebSocket envelope and subscribe/snapshot/ui-event frame contract
    - Path: internal/api/dashboard.go
      Note: HTTP dashboard route and snapshot response contract
    - Path: internal/dashboard/names.go
      Note: Frontend UI event names and entity kind constants
    - Path: proto/claw/dashboard/v1/dashboard.proto
      Note: Frontend payload/entity schema source of truth
ExternalSources: []
Summary: Frontend implementation handoff for the sessionstream-backed claw agent dashboard.

**Status: Fully implemented.** All suggested modules, Storybook scenarios, entity cards, WebSocket manager, normalized entity store, and RTK Query endpoints are complete. The preset launcher (CLAW-DASHBOARD-PRESET-UI) extends this foundation with protobuf-typed preset endpoints.
LastUpdated: 2026-05-12T20:47:48.368302928-04:00
WhatFor: Give the frontend designer a clear contract, API map, UI model, and implementation sequence for the web dashboard.
WhenToUse: Use before starting React/RTK/os-core/Storybook work for CLAW-STREAMING-DASHBOARD.
---


# Frontend Designer Handoff

## Purpose

This handoff is for the designer/engineer implementing the web side of the streaming agent dashboard. The backend now exposes a sessionstream-backed API and WebSocket transport for watching pi agent runs as typed timeline entities. The frontend should not poll legacy `/v1/runs` for the new dashboard experience; it should use the new `/api/dashboard/*` routes and reduce snapshots/live UI events into a normalized entity store.

The backend implementation is complete enough to start frontend work. The remaining backend limitations are explicit and should be reflected in the UI: stop/abort/get-state controls exist as route/command names but currently return unsupported errors until the runtime owns live cancellation handles.

## Backend status at handoff

Implemented server-side phases:

- Protobuf schema: `proto/claw/dashboard/v1/dashboard.proto`
- Generated Go protobuf: `internal/pb/proto/claw/dashboard/v1/dashboard.pb.go`
- Name constants: `internal/dashboard/names.go`
- Schema registration: `internal/dashboard/schema.go`
- Shared projector: `internal/dashboard/projector.go`
- UI/timeline projection adapters: `internal/dashboard/projections.go`
- Pi RPC frame mapper: `internal/dashboard/frame_mapper.go`
- Runtime observer hooks: `internal/runtime/observer.go`, `internal/runtime/runtime.go`
- Dashboard service and Hub wiring: `internal/dashboard/service.go`
- Dashboard HTTP/WebSocket handlers: `internal/api/dashboard.go`, `internal/api/server.go`
- CLI serve wiring and dashboard DB flags: `internal/commands/root.go`

Current validation commands pass:

```bash
go test ./internal/api ./internal/dashboard ./internal/commands
go test ./...
docmgr doctor --ticket CLAW-STREAMING-DASHBOARD --stale-after 30
```

## How to run the backend locally

From the repository root:

```bash
go run ./cmd/claw-agent serve \
  --addr :8787 \
  --runs-dir .claw-runs \
  --dashboard-db .claw-runs/dashboard-sessionstream.db
```

Useful serve flags:

| Flag | Purpose |
|---|---|
| `--addr` | HTTP listen address, default `:8787`. |
| `--runs-dir` | Scratch directory for runtime files, default `.claw-runs`. |
| `--output-db` | Legacy runtime output SQLite DB override. |
| `--dashboard-db` | Sessionstream hydration SQLite DB path. Defaults to `<runs-dir>/dashboard-sessionstream.db`. |
| `--dashboard-dsn` | Raw SQLite DSN for the dashboard hydration store. Overrides `--dashboard-db`. |
| `--disable-dashboard` | Serves only legacy REST/UI endpoints; `/api/dashboard/*` returns unavailable/not mounted behavior. |

Health check:

```bash
curl http://localhost:8787/healthz
```

Empty snapshot check:

```bash
curl http://localhost:8787/api/dashboard/sessions/smoke-run
```

## HTTP API contract

### Start a streaming run

```http
POST /api/dashboard/sessions
Content-Type: application/json
```

Request body:

```json
{
  "run_id": "optional-client-generated-id",
  "input_db_path": "tmp/input.db",
  "output_db_path": "tmp/output.db",
  "agent_image": "claw-pi-agent:latest",
  "prompt": "Inspect /data/input.db and summarize what you find.",
  "session_path": "optional/pi-session.jsonl",
  "pi_home_path": "optional/host/pi/home",
  "pi_home_read_only": false,
  "no_docker": false,
  "pi_mode": "rpc"
}
```

Response:

```json
{
  "sessionId": "same-as-run-id",
  "runId": "same-as-run-id",
  "accepted": true,
  "status": "starting"
}
```

Frontend rule: treat `sessionId` as the canonical run id. The backend invariant is:

```text
run_id == sessionstream.SessionId == sessionId returned by POST /api/dashboard/sessions
```

If `run_id` is omitted, the server generates one.

### Get a snapshot

```http
GET /api/dashboard/sessions/{sessionId}
```

Response shape:

```json
{
  "sessionId": "run-123",
  "snapshotOrdinal": "4",
  "status": "running",
  "entities": [
    {
      "kind": "ClawRun",
      "id": "run-123",
      "createdOrdinal": "0",
      "lastEventOrdinal": "0",
      "tombstone": false,
      "payload": {
        "runId": "run-123",
        "status": "running",
        "prompt": "..."
      }
    }
  ]
}
```

Important: the current local `sessionstream.TimelineEntity` does not expose per-entity ordinal fields, so `createdOrdinal` and `lastEventOrdinal` are currently placeholder strings. Use `snapshotOrdinal` for session-level snapshot freshness.

### WebSocket transport

```text
GET /api/dashboard/ws
```

After connecting, the server sends:

```json
{
  "type": "hello",
  "connectionId": "conn-1"
}
```

Subscribe to a run session:

```json
{
  "type": "subscribe",
  "sessionId": "run-123",
  "sinceOrdinal": "0"
}
```

The server replies with a snapshot frame, then a subscribed acknowledgement:

```json
{
  "type": "snapshot",
  "sessionId": "run-123",
  "ordinal": "4",
  "entities": [
    {
      "kind": "ClawMessage",
      "id": "message-1",
      "tombstone": false,
      "payload": {
        "messageId": "message-1",
        "runId": "run-123",
        "role": "assistant",
        "text": "partial text",
        "streaming": true
      }
    }
  ]
}
```

```json
{
  "type": "subscribed",
  "sessionId": "run-123",
  "sinceOrdinal": "0"
}
```

Live UI events arrive as:

```json
{
  "type": "ui-event",
  "sessionId": "run-123",
  "ordinal": "5",
  "name": "ClawMessageUpsert",
  "payload": {
    "message": {
      "messageId": "message-1",
      "runId": "run-123",
      "role": "assistant",
      "text": "partial text plus more",
      "streaming": true
    }
  }
}
```

Ping/pong:

```json
{ "type": "ping" }
```

```json
{ "type": "pong" }
```

Unsubscribe:

```json
{
  "type": "unsubscribe",
  "sessionId": "run-123"
}
```

### Dashboard aggregate session

The backend also publishes run list updates to the aggregate session:

```text
sessionId = "dashboard"
```

Use this session for an overview/run-list page. Subscribe to both:

1. `dashboard` for run list updates
2. the selected run id for detailed timeline updates

### Stop and abort controls

Routes exist but are intentionally not implemented semantically yet:

```http
POST /api/dashboard/sessions/{sessionId}/stop
POST /api/dashboard/sessions/{sessionId}/abort
```

Current response is `501` with an error message containing `not supported`.

Frontend guidance:

- You may show disabled stop/abort buttons with a tooltip: “Backend runtime cancellation is not available yet.”
- If you expose them for testing, handle `501` as an expected unsupported state, not as an unexpected crash.

## Entity model for frontend state

The frontend should maintain a normalized entity store keyed by `kind` and `id`.

Suggested TypeScript shape:

```ts
type EntityKind =
  | 'ClawRun'
  | 'ClawMessage'
  | 'ClawToolExecution'
  | 'ClawBashExecution'
  | 'ClawThinking'
  | 'ClawRawFrame';

type TimelineEntity<T = unknown> = {
  kind: EntityKind;
  id: string;
  tombstone?: boolean;
  payload: T;
};

type EntityState = {
  byKind: Record<string, Record<string, TimelineEntity>>;
  orderByKind: Record<string, string[]>;
};
```

Reduction rule:

```ts
function upsertEntity(entity: TimelineEntity) {
  state.byKind[entity.kind][entity.id] = entity;
  if (!state.orderByKind[entity.kind].includes(entity.id)) {
    state.orderByKind[entity.kind].push(entity.id);
  }
}
```

Do not implement frontend text accumulation by appending deltas. The backend projector already accumulates text, thinking, tool output, and bash output into entity payloads. The frontend should upsert the entity as authoritative current state.

## UI event names

From `internal/dashboard/names.go`:

| UI event name | Payload wrapper | Entity kind |
|---|---|---|
| `ClawRunUpsert` | `{ run }` | `ClawRun` |
| `ClawMessageUpsert` | `{ message }` | `ClawMessage` |
| `ClawToolExecutionUpsert` | `{ toolExecution }` in JSON | `ClawToolExecution` |
| `ClawBashExecutionUpsert` | `{ bashExecution }` in JSON | `ClawBashExecution` |
| `ClawThinkingUpsert` | `{ thinking }` | `ClawThinking` |
| `ClawRawFrameUpsert` | `{ rawFrame }` | `ClawRawFrame` |
| `ClawRunListChanged` | `{ runs }` | overview list |

Because protobuf JSON uses lowerCamelCase, Go fields such as `tool_execution` become JSON keys like `toolExecution`.

Suggested live event reducer:

```ts
function reduceUIEvent(frame: UIEventFrame) {
  switch (frame.name) {
    case 'ClawRunUpsert':
      upsertEntity({ kind: 'ClawRun', id: frame.payload.run.runId, payload: frame.payload.run });
      break;
    case 'ClawMessageUpsert':
      upsertEntity({ kind: 'ClawMessage', id: frame.payload.message.messageId, payload: frame.payload.message });
      break;
    case 'ClawToolExecutionUpsert':
      upsertEntity({ kind: 'ClawToolExecution', id: frame.payload.toolExecution.toolCallId, payload: frame.payload.toolExecution });
      break;
    case 'ClawBashExecutionUpsert':
      upsertEntity({ kind: 'ClawBashExecution', id: frame.payload.bashExecution.executionId, payload: frame.payload.bashExecution });
      break;
    case 'ClawThinkingUpsert':
      upsertEntity({ kind: 'ClawThinking', id: frame.payload.thinking.messageId, payload: frame.payload.thinking });
      break;
    case 'ClawRawFrameUpsert':
      upsertEntity({ kind: 'ClawRawFrame', id: frame.payload.rawFrame.frameId, payload: frame.payload.rawFrame });
      break;
    case 'ClawRunListChanged':
      replaceRunList(frame.payload.runs ?? []);
      break;
  }
}
```

## Domain payloads to render

### Run

`ClawRunEntity` fields:

- `runId`
- `inputDbPath`
- `outputDbPath`
- `agentImage`
- `status`
- `error`
- `startedAtMs`
- `finishedAtMs`
- `durationMs`
- `prompt`

Design suggestions:

- Run list card: status badge, started time, duration, first line of prompt.
- Run detail header: prompt, input DB, output DB, status, error if present.
- Status colors: idle/starting/running/completed/failed/canceled should be visually distinct, but tolerate unknown strings.

### Message

`ClawMessageEntity` fields:

- `messageId`
- `runId`
- `role`
- `text`
- `streaming`
- `finishReason`
- `parentMessageId`
- `createdAtMs`
- `updatedAtMs`

Design suggestions:

- Render assistant text as markdown only after sanitization.
- Show a streaming cursor/spinner while `streaming` is true.
- Preserve partial text if the run fails.

### Thinking

`ClawThinkingEntity` fields:

- `messageId`
- `runId`
- `text`
- `streaming`
- `parentMessageId`

Design suggestions:

- Render as collapsible “thinking”/“reasoning” panel.
- Default collapsed if long.
- Use subdued styling distinct from final answer text.

### Tool execution

`ClawToolExecutionEntity` fields:

- `toolCallId`
- `runId`
- `toolName`
- `input`
- `result`
- `status`
- `startedAtMs`
- `finishedAtMs`
- `durationMs`

Design suggestions:

- Card with tool name, status badge, input JSON block, output/result block.
- Keep very long outputs collapsible.
- Support streaming/partial output by replacing the current card payload on each upsert.

### Bash execution

`ClawBashExecutionEntity` fields:

- `executionId`
- `runId`
- `command`
- `output`
- `exitCode`
- `executedAtMs`

Design suggestions:

- Terminal-like card.
- Monospace command and output.
- Exit code badge.

### Raw frame

`ClawRawFrameEntity` fields:

- `frameId`
- `runId`
- `frameType`
- `rawJson`
- `observedAtMs`

Design suggestions:

- Put behind a “Debug / raw frames” toggle.
- Syntax-highlight JSON if possible.
- Raw frames are expected for unsupported/unknown protocol events, not necessarily errors.

## Suggested frontend architecture

Use the same layering that worked in `os-chat`:

```text
RTK Query HTTP API
  - create session
  - fetch snapshot

WebSocket manager
  - connect /api/dashboard/ws
  - subscribe dashboard session
  - subscribe selected run session
  - dispatch snapshot and ui-event frames

Redux slice
  - normalized timeline entities by kind/id
  - run list from dashboard aggregate session
  - connection state
  - selected run id

React/os-core shell
  - run list panel
  - selected run timeline
  - inspector/debug panel

Storybook
  - entity cards
  - whole dashboard states
  - streaming snapshots/live event examples
```

Suggested modules:

```text
src/api/dashboardApi.ts        # RTK Query HTTP calls
src/ws/dashboardWs.ts          # WebSocket manager
src/store/dashboardSlice.ts    # normalized entities and reducers
src/types/dashboard.ts         # generated or hand-written protocol types
src/components/RunList.tsx
src/components/RunHeader.tsx
src/components/Timeline.tsx
src/components/MessageCard.tsx
src/components/ThinkingCard.tsx
src/components/ToolCard.tsx
src/components/BashCard.tsx
src/components/RawFrameCard.tsx
```

## Storybook scenarios to build first

Build UI components before connecting to live pi runs. Suggested stories:

1. Empty dashboard: no runs, idle connection.
2. Run list with mixed statuses: running, completed, failed.
3. Streaming assistant message: `streaming: true`, text growing.
4. Finished assistant message: `streaming: false`, `finishReason` set.
5. Thinking panel: collapsed and expanded.
6. Tool execution: started, streaming output, finished success, finished error.
7. Bash execution: command, output, non-zero exit.
8. Raw frame debug card.
9. Full run timeline combining message + thinking + tool + bash.
10. Error state: WebSocket disconnected, reconnect button visible.

## Reconnect expectations

Current WebSocket subscribe sends a fresh snapshot and then future live events. `sinceOrdinal` is accepted and echoed but is advisory; the transport does not replay missed UI events yet.

Frontend reconnect strategy:

1. Reconnect WebSocket.
2. Re-subscribe to `dashboard` and the selected run session with the last seen ordinal if available.
3. Treat the snapshot frame as authoritative and upsert/replace current entities for that session.
4. Resume applying live `ui-event` frames.

Do not assume hidden replay fills gaps. The snapshot is the recovery primitive for now.

## UX constraints from backend limitations

- Stop/abort are not real yet. Design disabled controls or handle `501` gracefully.
- `get_run_state` exists as a command name but has no HTTP route yet and is unsupported internally.
- Snapshot entity ordinals are placeholders in the HTTP snapshot response. Avoid designing UI behavior around per-entity ordinals for now.
- Unknown pi frames may appear as raw frame entities. Treat them as useful debug/protocol-discovery information.
- The legacy HTML page at `/` still exists but is not the target dashboard experience.

## First implementation sequence

1. Create protocol TypeScript types from the schema or hand-write a narrow set for the current JSON contract.
2. Implement the normalized entity slice and snapshot reducer.
3. Build Storybook cards for every entity kind.
4. Implement the dashboard WebSocket manager using the frame shapes above.
5. Implement RTK Query calls for `POST /api/dashboard/sessions` and `GET /api/dashboard/sessions/{id}`.
6. Build run list from the aggregate `dashboard` session.
7. Build run detail timeline from the selected run session.
8. Add connection state, reconnect, and error banners.
9. Wire start-run form to `POST /api/dashboard/sessions`.
10. Add disabled stop/abort UI or expected-501 handling.

## Code review checklist for frontend PR

- Does the reducer upsert authoritative entity payloads instead of appending text deltas locally?
- Does snapshot handling and live event handling share the same entity path?
- Does the UI subscribe to `dashboard` for run list and selected run id for detail?
- Does reconnect treat snapshots as authoritative?
- Are stop/abort unsupported responses handled gracefully?
- Are raw frames visible in a debug/inspector surface but not noisy in the default timeline?
- Are long tool/bash outputs collapsible?
- Are Storybook examples covering streaming and failure states?

## Backend contacts / files to inspect

| File | Why it matters |
|---|---|
| `proto/claw/dashboard/v1/dashboard.proto` | Source of truth for event/entity payload fields. |
| `internal/dashboard/names.go` | Source of truth for UI event names and entity kinds. |
| `internal/api/dashboard.go` | HTTP response shapes and route behavior. |
| `sessionstream/pkg/sessionstream/transport/ws/server.go` | WebSocket frame envelope shapes. |
| `internal/dashboard/projector.go` | Defines how backend events become current entities. |
| `internal/dashboard/frame_mapper.go` | Explains which pi frames currently become typed entities vs raw frames. |

## Implementation status (2026-05-13)

All items from the "Suggested frontend architecture" and "First implementation sequence" sections are complete.

### Modules implemented

| Suggested module | Actual file | Status |
|---|---|---|
| `src/api/dashboardApi.ts` | `web/src/services/dashboardApi.ts` | ✅ RTK Query with preset protobuf `fromJson` transforms |
| `src/ws/dashboardWs.ts` | `web/src/ws/wsManager.ts` | ✅ Connect, subscribe, snapshot, UI event dispatch, ping/pong |
| — | `web/src/ws/reduceUIEvent.ts` | ✅ Event reducer mapping UI event names to entity upserts |
| `src/store/dashboardSlice.ts` | `web/src/store/dashboardSlice.ts` | ✅ Normalized entity store, snapshot apply, run selection |
| `src/types/dashboard.ts` | `web/src/types/dashboard.ts` | ✅ Hand-written types matching protojson shapes |
| `src/components/RunList.tsx` | `web/src/components/organisms/RunList/RunList.tsx` | ✅ |
| `src/components/RunHeader.tsx` | `web/src/components/organisms/RunHeader/RunHeader.tsx` | ✅ |
| `src/components/Timeline.tsx` | `web/src/components/organisms/Timeline/Timeline.tsx` | ✅ |
| `src/components/MessageCard.tsx` | `web/src/components/molecules/MessageCard/MessageCard.tsx` | ✅ |
| `src/components/ThinkingCard.tsx` | `web/src/components/molecules/ThinkingCard/ThinkingCard.tsx` | ✅ |
| `src/components/ToolCard.tsx` | `web/src/components/molecules/ToolCard/ToolCard.tsx` | ✅ |
| `src/components/BashCard.tsx` | `web/src/components/molecules/BashCard/BashCard.tsx` | ✅ |
| `src/components/RawFrameCard.tsx` | `web/src/components/molecules/RawFrameCard/RawFrameCard.tsx` | ✅ |
| — | `web/src/components/organisms/DashboardShell/DashboardShell.tsx` | ✅ Full shell with scenario launcher integration |
| — | `web/src/components/atoms/StreamingCursor/StreamingCursor.tsx` | ✅ |
| — | `web/src/components/atoms/StatusDot/StatusDot.tsx` | ✅ |
| — | `web/src/components/atoms/CollapsibleCode/CollapsibleCode.tsx` | ✅ |
| — | `web/src/components/atoms/Timestamp/Timestamp.tsx` | ✅ |
| — | `web/src/components/organisms/DebugPane/DebugPane.tsx` | ✅ |

### Implementation sequence items

| # | Item | Status |
|---|---|---|
| 1 | Protocol TypeScript types | ✅ `types/dashboard.ts` |
| 2 | Normalized entity slice + snapshot reducer | ✅ `store/dashboardSlice.ts` |
| 3 | Storybook cards for every entity kind | ✅ All card components have `.stories.tsx` |
| 4 | WebSocket manager | ✅ `ws/wsManager.ts` |
| 5 | RTK Query HTTP calls | ✅ `services/dashboardApi.ts` |
| 6 | Run list from dashboard aggregate session | ✅ `DashboardShell` subscribes to `"dashboard"` session |
| 7 | Run detail timeline from selected run | ✅ `Timeline` renders entities filtered by `selectedRunId` |
| 8 | Connection state, reconnect, error banners | ✅ `wsStatus` in Redux, `StatusDot` in status bar |
| 9 | Start-run form wired to POST | ✅ `StartRunForm` + `ScenarioLauncher` + RTK Query |
| 10 | Stop/abort UI | ✅ Buttons exist, handlers return 501 |

### Key architectural decisions

1. **Dashboard entity types are hand-written, not protobuf-generated.** The protobuf `Message<T>` types use `bigint` for int64 fields and require `$typeName`. The WebSocket delivers plain JSON with JavaScript numbers. Hand-written interfaces match what the transport actually provides.

2. **Preset endpoints use protobuf `fromJson`.** Unlike dashboard entities (WS transport), preset endpoints use HTTP + protojson. `dashboardApi.ts` uses `fromJson(PresetListResponseSchema, response)` in `transformResponse`.

3. **Entity store is normalized by kind/id.** `byKind[EntityKind][id]` holds the latest entity. `orderByKind[EntityKind]` preserves insertion order. Snapshots and UI events both call `upsertEntity`.

4. **No local text accumulation.** The backend projector accumulates text, thinking, and tool output. Frontend upserts the authoritative entity payload on each event.

5. **Scenario launcher split layout.** The catalog lives in the sidebar, the parameter form in the main content area. State is managed locally in `DashboardShell`, not in Redux.

### Protobuf schema alignment

The protobuf schema (`proto/claw/dashboard/v1/dashboard.proto`) defines all entity types and UI event wrappers. The generated TypeScript types exist at `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts` for reference. The hand-written types in `dashboard.ts` match these shapes structurally but use `number` instead of `bigint` for int64 fields.
