---
Title: Timeline UX and Sessionstream Protobuf Implementation Guide
Ticket: CLAW-DASHBOARD-TIMELINE-UX
Status: active
Topics:
    - dashboard
    - frontend
    - protobuf
    - sessionstream
    - ux
DocType: design
Intent: long-term
Owners: []
RelatedFiles:
    - Path: internal/dashboard/frame_mapper.go
      Note: |-
        RPC tool frame mapper likely needs args extraction for visible tool call arguments
        Maps tool args/partialResult from real RPC frames (commit 5202fd2)
    - Path: internal/dashboard/projector.go
      Note: Shared projector groups tool events by toolCallId and emits timeline/UI entity upserts
    - Path: internal/dashboard/ws_proto.go
      Note: Protobuf WebSocket adapter provides UI event ordinals needed for ordering
    - Path: proto/claw/dashboard/v1/dashboard.proto
      Note: Thinking timestamp fields complete date/time block headers (commit 2549512)
    - Path: web/src/App.css
      Note: Grid layout reserves debug pane space (commit 5202fd2)
    - Path: web/src/App.tsx
      Note: |-
        Selected-run timeline derivation currently groups entities by kind instead of true event order
        Implemented ordinal-based selected-run timeline sorting (commit f730a9e)
    - Path: web/src/components/molecules/ThinkingCard/ThinkingCard.stories.tsx
      Note: Markdown/default-expanded thinking stories (commit 4302739)
    - Path: web/src/components/molecules/ThinkingCard/ThinkingCard.tsx
      Note: |-
        Thinking card should render markdown and default expanded
        Thinking markdown rendering and default-expanded behavior (commit 5202fd2)
    - Path: web/src/components/molecules/ToolCard/ToolCard.stories.tsx
      Note: Tool arguments/result story fixture (commit 4302739)
    - Path: web/src/components/molecules/ToolCard/ToolCard.tsx
      Note: |-
        Tool card should show arguments and grouped results
        Tool arguments and grouped result rendering (commit 5202fd2)
    - Path: web/src/components/organisms/DebugPane/DebugPane.css
      Note: Fixed debug pane currently overlaps timeline instead of reserving layout space
    - Path: web/src/components/organisms/Timeline/Timeline.stories.tsx
      Note: Interleaved thinking/tool/message story fixture (commit 4302739)
    - Path: web/src/store/dashboardSlice.ts
      Note: |-
        Normalized entity storage needs first/last ordinal metadata to preserve transcript ordering
        Preserves first/last ordinals across entity upserts (commit f730a9e)
    - Path: web/src/types/dashboard.ts
      Note: Frontend TimelineEntity type should carry ordering metadata separate from protobuf wire types
    - Path: web/src/ws/snapshotMapping.ts
      Note: Maps snapshot ordinals and sort timestamps into view entities (commit f730a9e)
ExternalSources: []
Summary: Implementation guide for fixing dashboard timeline ordering, markdown rendering, tool grouping, timestamps, raw-frame UX, code CSS, and layout overlap after the protobuf WebSocket/RPC streaming cutover.
LastUpdated: 2026-05-14T16:30:00-04:00
WhatFor: Use this when implementing or reviewing the next dashboard UX pass for interleaved RPC events and sessionstream protobuf timeline entities.
WhenToUse: Before changing timeline rendering, frame mapping, dashboard protobuf entities, or the WebSocket/sessionstream hydration path.
---




# Timeline UX and Sessionstream Protobuf Implementation Guide

## Goal

This document is a design and implementation guide for fixing the current dashboard timeline UX after the RPC-mode and protobuf WebSocket cutover. It is written for a new intern who has not worked on the project before. It explains the system from the runtime frame source through Go projection, sessionstream transport, TypeScript normalization, Redux ordering, and React rendering.

The concrete user-visible problems to fix are:

- thinking blocks should render as markdown and be expanded by default;
- every timeline block should show date/time in its header;
- the timeline must preserve the true interleaving of thinking, tool calls, tool results, bash output, and assistant messages;
- code block CSS currently produces hard-to-read underlines/visual artifacts;
- tool call arguments should be visible, and tool call results should be grouped with the matching call;
- `Show raw frames` is unclear and should become an explicit developer/debug affordance;
- the debug/sidebar layout must not overlap the main timeline; the main timeline must shrink to the available width.

The guide also explains the relevant sessionstream protobuf pieces because several of the fixes depend on the difference between a transport event ordinal, a projected timeline entity, and the frontend's current per-kind insertion order.

## Current state in one paragraph

The backend runs pi in RPC mode by default. Pi emits JSONL frames such as `message_update`, `tool_execution_start`, `tool_execution_update`, and `tool_execution_end`. The Go runtime records those frames in SQLite and notifies the dashboard observer. The dashboard maps frames into typed protobuf events, projects those events into timeline entities, wraps entity upserts in UI events, and sends generated sessionstream protobuf JSON frames over `/api/dashboard/ws`. The frontend decodes those frames, normalizes generated protobuf payloads into plain TypeScript view entities, stores them in Redux by entity kind and id, then renders the selected run timeline from those normalized entities.

That architecture works, but the current UI loses important ordering information because `App.tsx` groups entities by kind before rendering. It renders all `ClawThinking` entities before all `ClawMessage` entities before all `ClawToolExecution` entities. This is not a real transcript order. RPC runs are interleaved: the agent thinks, starts tools, receives tool output, thinks again, and then sends messages. The next implementation pass should make chronological or ordinal order the primary timeline order.

## User-reported example session

The user pointed at this run as an example:

```text
inventory-reorder-v1-20260514T194913.819471434
```

The run artifacts were found at:

```text
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/.claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/
  input.db
  output.db
  preset.json
  prompt.md
  session.jsonl
```

The `session.jsonl` file is not the best source for RPC timeline debugging in this run. It contains higher-level session entries such as `message`, `session`, `model_change`, and `thinking_level_change`. The detailed live RPC frames are in `output.db`, table `rpc_events`:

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

Observed event counts for this run were:

| RPC event type | Count |
|---|---:|
| `message_update` | 1264 |
| `extension_ui_request` | 818 |
| `tool_execution_update` | 24 |
| `message_start` | 21 |
| `message_end` | 21 |
| `tool_execution_start` | 13 |
| `tool_execution_end` | 13 |
| `turn_start` | 7 |
| `turn_end` | 7 |
| `response` | 1 |
| `agent_start` | 1 |
| `agent_end` | 1 |

A real tool-call start frame from the run looked like this:

```json
{
  "type": "tool_execution_start",
  "toolCallId": "call_82de7468bccc42f29dd7d692",
  "toolName": "bash",
  "args": {
    "command": "sqlite3 /data/input.db \".schema\""
  }
}
```

A matching tool-result frame looked like this:

```json
{
  "type": "tool_execution_end",
  "toolCallId": "call_82de7468bccc42f29dd7d692",
  "toolName": "bash",
  "result": {
    "content": [
      {
        "type": "text",
        "text": "CREATE TABLE IF NOT EXISTS ..."
      }
    ]
  },
  "isError": false
}
```

The dashboard should present this as one tool card:

- header: tool name, status, start time, finish time, duration;
- arguments section: formatted `args` object;
- result section: formatted `result` object or extracted text;
- optional raw JSON/details section for debugging.

It should not show the start and result as unrelated blocks.

## End-to-end architecture

The dashboard data path has seven stages.

```mermaid
flowchart TD
  A[pi RPC JSONL frame] --> B[internal/pi RPCClient]
  B --> C[internal/runtime Runtime]
  C --> D[Runtime observer]
  D --> E[internal/dashboard frame mapper]
  E --> F[sessionstream Event]
  F --> G[internal/dashboard projector]
  G --> H[sessionstream TimelineEntity]
  G --> I[sessionstream UIEvent]
  I --> J[protobuf WebSocket ServerFrame]
  J --> K[web/src/ws decoder]
  K --> L[Redux dashboardSlice]
  L --> M[React timeline cards]

  C --> N[output.db rpc_events]
  N --> O[debug/replay evidence]

  style E fill:#dcfce7,stroke:#16a34a
  style G fill:#dbeafe,stroke:#2563eb
  style J fill:#f3e8ff,stroke:#7e22ce
  style L fill:#fef9c3,stroke:#ca8a04
```

### Stage 1: pi RPC frames

The primary input is the pi RPC JSONL stream. In RPC mode, pi emits structured frames to stdout. The runtime path is in:

```text
internal/runtime/runtime.go
internal/pi/rpc_client.go
internal/pi/rpc_types.go
```

The current dashboard default is RPC mode, not print mode. Empty `pi_mode` is normalized to `runtime.DefaultPiMode`, which is `"rpc"`.

### Stage 2: runtime observer

The runtime still writes legacy SQLite tables, but it also notifies dashboard observers. This preserves existing run logging while adding the live dashboard stream.

Relevant file:

```text
internal/dashboard/observer.go
```

Conceptual interface:

```go
type Observer interface {
    RunCreated(ctx context.Context, run store.Run)
    RunStatusChanged(ctx context.Context, runID string, status string, errMsg string, finished bool)
    ProcessOutput(ctx context.Context, runID string, source string, line string)
    RPCFrame(ctx context.Context, runID string, frame pirpc.Frame)
}
```

The observer boundary is important. UI fixes should not require the runtime to know how a React card is rendered.

### Stage 3: RPC frame mapper

Relevant file:

```text
internal/dashboard/frame_mapper.go
```

The mapper translates raw pi frames into dashboard protobuf events. Examples:

| RPC frame | Dashboard event |
|---|---|
| `message_update` with text | `ClawAgentTextDelta` |
| `message_update` with thinking | `ClawAgentThinkingDelta` |
| `tool_execution_start` | `ClawToolExecutionStarted` |
| `tool_execution_update` | `ClawToolExecutionUpdate` |
| `tool_execution_end` | `ClawToolExecutionFinished` |
| unknown frame | `ClawRawFrameEvent` |

The mapper currently extracts tool arguments from keys named `input`, `arguments`, or `command`. The real frame uses `args`. This is likely why tool arguments are missing in the UI.

Current code excerpt to revisit:

```go
input := anyString(top, "input", "arguments", "command")
```

Implementation guidance:

```go
// Add "args" to the accepted keys.
input := anyString(top, "input", "arguments", "args", "command")

// Preserve nested tool args too.
input = firstNonEmpty(input, anyString(nested, "input", "arguments", "args", "command"))
```

Because `anyString` JSON-marshals non-string values, `args: {"command":"..."}` will become a JSON string suitable for `CollapsibleCode` formatting.

### Stage 4: shared projector

Relevant file:

```text
internal/dashboard/projector.go
```

The projector consumes dashboard protobuf events and emits timeline entities plus UI event upserts. The system intentionally uses one shared projector for snapshots and live updates.

The current projector updates a single `ClawToolExecutionEntity` by `toolCallId`. That is the correct grouping identity. The missing tool-argument display is probably upstream in `parseToolFrame`, not in the React card.

Tool grouping invariant:

```text
tool_execution_start.toolCallId == tool_execution_update.toolCallId == tool_execution_end.toolCallId
```

Projector pseudocode:

```go
func projectToolStarted(view, event):
    entity := currentToolEntity(view, event.toolCallId)
    entity.toolCallId = event.toolCallId
    entity.runId = event.runId
    entity.toolName = event.toolName
    entity.input = event.input
    entity.status = "running"
    entity.startedAtMs = now
    return upsert(entity)

func projectToolUpdate(view, event):
    entity := currentToolEntity(view, event.toolCallId)
    if event.accumulatedOutput != "":
        entity.result = event.accumulatedOutput
    else:
        entity.result += event.outputDelta
    entity.status = "running"
    return upsert(entity)

func projectToolFinished(view, event):
    entity := currentToolEntity(view, event.toolCallId)
    entity.toolName = firstNonEmpty(event.toolName, entity.toolName)
    entity.result = firstNonEmpty(event.result, entity.result)
    entity.status = event.status
    entity.finishedAtMs = now
    entity.durationMs = event.durationMs or now - entity.startedAtMs
    return upsert(entity)
```

### Stage 5: sessionstream protobuf transport

Relevant backend file:

```text
internal/dashboard/ws_proto.go
```

Relevant frontend files:

```text
web/src/ws/protobuf.ts
web/src/ws/wsManager.ts
web/src/ws/snapshotMapping.ts
web/src/ws/uiEventMapping.ts
web/src/pb/external/sessionstream/transport_pb.ts
web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts
```

The hard-cut WebSocket transport uses generated protobuf JSON frames. Legacy frames such as `{ "type": "subscribe" }` are intentionally unsupported.

Client subscribe frame:

```json
{
  "subscribe": {
    "sessionId": "dashboard",
    "sinceSnapshotOrdinal": "0"
  }
}
```

Server UI event frame:

```json
{
  "uiEvent": {
    "sessionId": "dashboard",
    "eventOrdinal": "7",
    "name": "ClawRunUpsert",
    "payload": {
      "@type": "type.googleapis.com/claw.dashboard.v1.ClawRunUpsert",
      "run": {
        "runId": "run-1",
        "status": "running"
      }
    }
  }
}
```

The crucial transport field for ordering is `eventOrdinal`. The frontend currently records `lastOrdinal` and debug event ordinals, but the normalized `TimelineEntity` does not keep the ordinal that delivered it. That makes a correct transcript order difficult after entity normalization.

### Stage 6: TypeScript normalization

Relevant files:

```text
web/src/ws/snapshotMapping.ts
web/src/ws/uiEventMapping.ts
web/src/types/dashboard.ts
```

Generated protobuf payloads are converted into plain TypeScript payloads. For example:

```ts
export function toolExecutionPayload(toolExecution: ClawToolExecutionEntity): Record<string, unknown> {
  return {
    toolCallId: toolExecution.toolCallId,
    runId: toolExecution.runId,
    toolName: toolExecution.toolName,
    input: toolExecution.input,
    result: toolExecution.result,
    status: toolExecution.status,
    startedAtMs: numberFromBigInt(toolExecution.startedAtMs),
    finishedAtMs: numberFromBigInt(toolExecution.finishedAtMs),
    durationMs: numberFromBigInt(toolExecution.durationMs),
  };
}
```

The frontend view type currently does not include timeline ordering metadata:

```ts
export interface TimelineEntity {
  kind: EntityKind | string;
  id: string;
  tombstone: boolean;
  payload: Record<string, unknown>;
}
```

Recommended extension:

```ts
export interface TimelineEntity {
  kind: EntityKind | string;
  id: string;
  tombstone: boolean;
  payload: Record<string, unknown>;

  /** First server UI event ordinal that introduced this entity in this session. */
  firstOrdinal?: number;

  /** Last server UI event ordinal that updated this entity in this session. */
  lastOrdinal?: number;

  /** Timestamp used as a fallback for sorting and card headers. */
  sortTimeMs?: number;
}
```

Snapshots may not expose a trustworthy per-entity ordinal in the local sessionstream version. In that case, snapshots should use entity timestamps as fallback. Live UI events should always stamp `lastOrdinal` from `frame.eventOrdinal` at the WebSocket boundary.

### Stage 7: Redux ordering and React timeline rendering

Relevant files:

```text
web/src/store/dashboardSlice.ts
web/src/App.tsx
web/src/components/organisms/Timeline/Timeline.tsx
web/src/components/molecules/MessageCard/MessageCard.tsx
web/src/components/molecules/ThinkingCard/ThinkingCard.tsx
web/src/components/molecules/ToolCard/ToolCard.tsx
web/src/components/molecules/BashCard/BashCard.tsx
web/src/components/molecules/RawFrameCard/RawFrameCard.tsx
```

The current selected-run timeline derivation in `App.tsx` is the main source of incorrect visual order:

```ts
const RENDER_ORDER: EntityKind[] = ['ClawThinking', 'ClawMessage', 'ClawToolExecution', 'ClawBashExecution', 'ClawRawFrame'];

for (const kind of RENDER_ORDER) {
  const ids = orderByKind[kind] ?? [];
  for (const id of ids) {
    const e = byKind[kind]?.[id];
    if (e && (e.payload?.runId === selectedRunId || id === selectedRunId)) {
      timelineEntities.push(e);
    }
  }
}
```

This produces a type-grouped order, not an event order. Replace this with a selector that collects all selected-run entities and sorts them by `firstOrdinal` or `sortTimeMs`.

Recommended selector pseudocode:

```ts
function selectTimelineEntities(state, runId): TimelineEntity[] {
  const out: TimelineEntity[] = [];

  for (const kind of Object.keys(state.dashboard.byKind)) {
    for (const entity of Object.values(state.dashboard.byKind[kind])) {
      if (entity.payload?.runId === runId || entity.id === runId) {
        if (entity.kind !== 'ClawRun') out.push(entity);
      }
    }
  }

  return out.sort(compareTimelineEntities);
}

function compareTimelineEntities(a, b) {
  const ao = a.firstOrdinal ?? a.lastOrdinal;
  const bo = b.firstOrdinal ?? b.lastOrdinal;
  if (ao != null && bo != null && ao !== bo) return ao - bo;

  const at = a.sortTimeMs ?? timestampFromPayload(a.payload);
  const bt = b.sortTimeMs ?? timestampFromPayload(b.payload);
  if (at !== bt) return at - bt;

  return tieBreakKind(a.kind) - tieBreakKind(b.kind);
}
```

Suggested tie-break kind order only applies when ordinal/time is equal:

```ts
const TIE_BREAK_KIND_ORDER = {
  ClawThinking: 10,
  ClawMessage: 20,
  ClawToolExecution: 30,
  ClawBashExecution: 40,
  ClawRawFrame: 90,
};
```

Do not use kind order as the primary order.

## Required implementation phases

### Phase 1: Reproduce and capture the problem

Use the inventory reorder run as evidence. The minimum reproduction commands are:

```bash
cd /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw
sqlite3 .claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db \
  "select id, event_type, raw_json from rpc_events where event_type in ('message_update','tool_execution_start','tool_execution_update','tool_execution_end','message_end') order by id limit 80;"
```

Expected observation:

- tool frames contain `toolCallId`, `toolName`, and `args`;
- message updates contain accumulated thinking/text under `message.content`;
- the correct visual timeline must follow `rpc_events.id` or sessionstream event ordinal, not entity kind.

If the run directory is unavailable, create a fixture file in the ticket `sources/` directory with a small sequence of frames:

```json
{"type":"message_update","message":{"role":"assistant","content":[{"type":"thinking","thinking":"I will inspect the schemas."}],"responseId":"r1","timestamp":1778788163985}}
{"type":"tool_execution_start","toolCallId":"call_1","toolName":"bash","args":{"command":"sqlite3 /data/input.db \".schema\""}}
{"type":"tool_execution_end","toolCallId":"call_1","toolName":"bash","result":{"content":[{"type":"text","text":"CREATE TABLE products ..."}]},"isError":false}
{"type":"message_update","message":{"role":"assistant","content":[{"type":"text","text":"The schema contains products and inventory."}],"responseId":"r2","timestamp":1778788165000}}
```

### Phase 2: Preserve ordering metadata through the frontend boundary

Add ordering metadata to the frontend `TimelineEntity` view type. The easiest implementation path is to stamp ordinals in the WebSocket manager when parsing a live UI event.

Pseudocode at the WebSocket boundary:

```ts
function handleUiEvent(frame: UiEventFrame) {
  const ordinal = numberFromBigInt(frame.eventOrdinal);
  const entities = parseUIEventEntities(frame);
  for (const entity of entities) {
    dispatch(upsertEntityAction({
      ...entity,
      firstOrdinal: existing?.firstOrdinal ?? ordinal,
      lastOrdinal: ordinal,
      sortTimeMs: sortTimeFromPayload(entity.payload),
    }));
  }
}
```

A cleaner version moves this into a reducer action that receives `{ entities, ordinal }`, so the reducer can preserve `firstOrdinal` across upserts.

Reducer-level pseudocode:

```ts
function upsertEntity(state, entity, ordinal?) {
  const existing = state.byKind[entity.kind]?.[entity.id];
  const next = {
    ...entity,
    firstOrdinal: existing?.firstOrdinal ?? entity.firstOrdinal ?? ordinal,
    lastOrdinal: ordinal ?? entity.lastOrdinal ?? existing?.lastOrdinal,
    sortTimeMs: entity.sortTimeMs ?? existing?.sortTimeMs ?? timestampFromPayload(entity.payload),
  };
  state.byKind[kind][id] = next;
}
```

This lets a tool call stay in its original position after later result updates. The card content updates in place, but its transcript position remains where the tool call started.

### Phase 3: Fix timeline derivation order

Move timeline selection out of `App.tsx` or at least replace the type-grouped loop with a collection-and-sort pass.

Implementation target:

```text
web/src/store/selectors.ts
```

Pseudocode:

```ts
export function selectTimelineForRun(state: RootState, runId: string | null): TimelineEntity[] {
  if (!runId) return [];

  return Object.values(state.dashboard.byKind)
    .flatMap((byId) => Object.values(byId))
    .filter((entity) => entity.payload?.runId === runId || entity.id === runId)
    .filter((entity) => entity.kind !== 'ClawRun')
    .filter((entity) => !entity.tombstone)
    .sort(compareTimelineEntityOrder);
}
```

Testing requirement:

- Insert a thinking entity at ordinal 10;
- insert a tool entity at ordinal 11;
- update the same tool entity at ordinal 12;
- insert a message entity at ordinal 13;
- assert render order is thinking, tool, message, not thinking, message, tool.

### Phase 4: Render thinking as markdown and expanded by default

Current file:

```text
web/src/components/molecules/ThinkingCard/ThinkingCard.tsx
```

Current behavior:

```ts
export function ThinkingCard({ payload, defaultCollapsed = true }: ThinkingCardProps) {
```

Required behavior:

- default collapsed should be `false`;
- body should use `MarkdownRenderer`, same as `MessageCard`;
- streaming placeholder should still show if there is no text;
- header should still allow collapse/expand.

Pseudocode:

```tsx
export function ThinkingCard({ payload, defaultCollapsed = false }: ThinkingCardProps) {
  ...
  {!collapsed && (
    <div className="thinking-card__body">
      {text ? <MarkdownRenderer content={text} /> : isStreaming ? <span>...</span> : null}
    </div>
  )}
}
```

CSS change:

```css
.thinking-card__body {
  font-style: normal;
  color: var(--hc-color-fg, #000);
}

.thinking-card__body .markdown-renderer {
  color: inherit;
}
```

Thinking text often contains structured lists, SQL snippets, and bullet points. Rendering it as plain italic text loses that structure.

### Phase 5: Add date/time headers to every block

Current `Timestamp` only renders time:

```text
web/src/components/atoms/Timestamp/Timestamp.tsx
```

Current output:

```ts
const str = date.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit', second: '2-digit' });
```

Required behavior:

- headers should show date and time, at least in a compact form;
- all timeline card headers should include a timestamp when available;
- a helper should decide which payload timestamp to use.

Recommended timestamp helper:

```ts
export function timestampFromPayload(payload: Record<string, unknown>): number | undefined {
  return firstNumber(
    payload.createdAtMs,
    payload.updatedAtMs,
    payload.startedAtMs,
    payload.finishedAtMs,
    payload.executedAtMs,
    payload.observedAtMs,
  );
}
```

Recommended `Timestamp` API:

```ts
export interface TimestampProps {
  ms: number;
  format?: 'time' | 'datetime' | 'date';
}
```

Recommended card header pattern:

```tsx
<div className="message-card__role">
  <span>{payload.role || 'assistant'}</span>
  {payload.createdAtMs ? <Timestamp ms={payload.createdAtMs} format="datetime" /> : null}
  {isStreaming && <StreamingCursor />}
</div>
```

For tool cards, show start and finish if both exist:

```tsx
<span className="tool-card__time">
  {payload.startedAtMs ? <Timestamp ms={payload.startedAtMs} format="datetime" /> : null}
  {payload.finishedAtMs ? <> → <Timestamp ms={payload.finishedAtMs} format="time" /></> : null}
</span>
```

### Phase 6: Display tool arguments and grouped results

Backend mapper fix:

```text
internal/dashboard/frame_mapper.go
```

Add `args` to the accepted input keys in `parseToolFrame`.

Frontend card fix:

```text
web/src/components/molecules/ToolCard/ToolCard.tsx
web/src/components/molecules/ToolCard/ToolCard.css
```

Use clearer labels:

- `Arguments` instead of `Input`;
- `Result` or `Partial result` depending on status;
- optional `Raw result` only if the extracted result is too complex.

Recommended `ToolCard` structure:

```tsx
<div className="tool-card">
  <header className="tool-card__header">
    <StatusDot ... />
    <span className="tool-card__name">{payload.toolName || 'unknown tool'}</span>
    <RunStatusPill status={payload.status || 'running'} />
    <Timestamp ... />
  </header>

  {payload.input && (
    <section className="tool-card__section">
      <h4>Arguments</h4>
      <CollapsibleCode code={formatJson(payload.input)} language="json" />
    </section>
  )}

  {payload.result && (
    <section className="tool-card__section">
      <h4>{payload.status === 'running' ? 'Partial result' : 'Result'}</h4>
      <CollapsibleCode code={formatToolResult(payload.result)} />
    </section>
  )}
</div>
```

`formatToolResult` should recognize protobuf/RPC content arrays:

```ts
function formatToolResult(raw: string): string {
  const parsed = JSON.parse(raw);
  const content = parsed?.content;
  if (Array.isArray(content)) {
    const text = content
      .filter((block) => block?.type === 'text' && typeof block.text === 'string')
      .map((block) => block.text)
      .join('\n');
    if (text) return text;
  }
  return JSON.stringify(parsed, null, 2);
}
```

Keep the raw JSON available in a collapsed section if useful, but optimize the default view for the operator reading the transcript.

### Phase 7: Fix code block CSS underlines and readability

Current code-related files:

```text
web/src/components/atoms/CollapsibleCode/CollapsibleCode.css
web/src/components/molecules/MarkdownRenderer/MarkdownRenderer.css
```

Likely problems:

- `text-decoration: underline` on buttons is fine for a toggle, but underlined toggles near code can visually read as code underlines;
- markdown inline code has borders and background, which can look noisy in dense output;
- pre/code blocks may inherit decoration or use too-tight line height;
- long lines may force layout overflow.

Required CSS properties for code readability:

```css
.collapsible-code pre,
.markdown-renderer pre {
  text-decoration: none;
  line-height: 1.45;
  white-space: pre;
  overflow-x: auto;
  max-width: 100%;
}

.collapsible-code pre code,
.markdown-renderer pre code {
  text-decoration: none;
  border: none;
  background: transparent;
  padding: 0;
  line-height: inherit;
}

.collapsible-code__toggle {
  text-decoration: none;
  border-bottom: 1px solid var(--hc-color-border, #000);
}
```

Add Storybook examples with:

- JSON tool arguments;
- SQL schema output;
- markdown fenced code block;
- very long shell command;
- output with underscores and URLs.

### Phase 8: Clarify `Show raw frames`

Current UI:

```text
Show raw frames
Hide raw frames
```

This is unclear because users do not know which frames are raw and why they would want them. Raw frames are fallback entities for pi RPC frames that the dashboard mapper does not understand, or optional debug frames if included in future options.

Recommended UX:

- Rename the control to `Developer: show unmapped RPC frames`.
- Put it near the debug pane controls, not as a primary timeline action.
- Add helper text or title:

```text
Shows raw pi RPC JSON frames that were not mapped to typed dashboard cards. Useful for mapper debugging.
```

If raw frames remain in the timeline, give them a clearly lower visual priority:

- muted border;
- collapsed by default;
- header includes `Unmapped RPC frame: <frameType>`;
- always includes observed date/time.

Alternative design:

- Remove raw frames from the main timeline entirely;
- keep them only in a separate debug drawer or debug pane.

Recommended for this project: keep the toggle but rename it and default it off.

### Phase 9: Fix layout overlap and available width

Current issue:

- `DebugPane` is `position: fixed` at right with `width: 380px`.
- `DashboardShell` takes full viewport width and does not reserve space for the debug pane.
- The debug pane can overlap the main timeline.

Relevant files:

```text
web/src/App.tsx
web/src/components/organisms/DashboardShell/DashboardShell.css
web/src/components/organisms/DebugPane/DebugPane.tsx
web/src/components/organisms/DebugPane/DebugPane.css
```

Current CSS:

```css
.debug-pane {
  position: fixed;
  right: 0;
  top: 0;
  bottom: 0;
  width: 380px;
  max-width: 48vw;
}
```

Recommended layout:

```tsx
<div className="dashboard-app-layout" data-debug-open={debugOpen || undefined}>
  <DashboardShell ... />
  {debugOpen && <DebugPane ... />}
</div>
```

Recommended CSS:

```css
.dashboard-app-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  height: 100vh;
  min-width: 0;
}

.dashboard-app-layout[data-debug-open] {
  grid-template-columns: minmax(0, 1fr) minmax(280px, 380px);
}

.debug-pane {
  position: static;
  width: auto;
  max-width: none;
  min-width: 0;
  height: 100vh;
}

.dashboard-shell,
.dashboard-shell__main,
.timeline {
  min-width: 0;
}
```

The `minmax(0, 1fr)` and `min-width: 0` details are important. Without them, long code blocks can force the grid column wider than the viewport and recreate overlap/overflow.

On mobile:

```css
@media (max-width: 840px) {
  .dashboard-app-layout,
  .dashboard-app-layout[data-debug-open] {
    grid-template-columns: 1fr;
    grid-template-rows: auto auto;
  }

  .debug-pane {
    height: 40vh;
    width: 100%;
  }
}
```

## Protobuf and schema considerations

The current dashboard protobuf entity types do not explicitly carry ordering metadata. There are two possible paths.

### Option A: frontend-only ordering from transport ordinals

Keep protobuf schema unchanged. Stamp `firstOrdinal` and `lastOrdinal` on frontend view entities when live `UiEventFrame`s arrive.

Pros:

- smallest schema change;
- fast to implement;
- preserves correct order for live events;
- enough for immediate UX fix.

Cons:

- snapshots may not have per-entity first ordinal;
- full reload order may need timestamp fallback;
- if local sessionstream snapshots emit placeholder ordinals, order is less exact after reconnect.

### Option B: add order fields to dashboard entity protobufs

Add fields such as `first_event_ordinal`, `last_event_ordinal`, and timestamps to all entity protobuf messages.

Pros:

- order survives snapshots and reloads;
- order is explicit in the API contract;
- less frontend inference.

Cons:

- requires protobuf schema migration and code generation;
- current sessionstream `TimelineEntity` may already have its own ordinal model that should not be duplicated casually;
- projector must set and preserve these fields.

### Recommendation

Use Option A for the immediate intern implementation. Add frontend-only `firstOrdinal`, `lastOrdinal`, and `sortTimeMs` to `TimelineEntity`. Record the limitation in tests and TODOs. If reconnect/reload ordering remains poor, promote the ordering fields into dashboard protobuf entities or align the local sessionstream snapshot API with real entity ordinals.

## Test plan

### Backend tests

Add/adjust tests in:

```text
internal/dashboard/frame_mapper_test.go
internal/dashboard/projector_test.go
```

Required backend assertions:

- `tool_execution_start` with `args` populates `ClawToolExecutionStarted.input`.
- `tool_execution_update` with `partialResult.content[0].text` becomes useful accumulated output or result text.
- start/update/end frames with the same `toolCallId` project into one `ClawToolExecutionEntity`.
- thinking frames retain accumulated markdown text.

Example test shape:

```go
func TestMapToolExecutionStartUsesArgs(t *testing.T) {
    frame := pirpc.Frame{Type: "tool_execution_start", Raw: json.RawMessage(`{
      "type":"tool_execution_start",
      "toolCallId":"call_1",
      "toolName":"bash",
      "args":{"command":"sqlite3 /data/input.db \".schema\""}
    }`)}

    events, err := MapRPCFrame("run-1", frame, FrameMapOptions{})
    require.NoError(t, err)
    require.Len(t, events, 1)
    payload := events[0].Payload.(*dashboardv1.ClawToolExecutionStarted)
    assert.Equal(t, "call_1", payload.ToolCallId)
    assert.Contains(t, payload.Input, "sqlite3 /data/input.db")
}
```

### Frontend unit tests

Add/adjust tests in:

```text
web/src/ws/mapping.test.ts
web/src/ws/protobuf.test.ts
web/src/store/dashboardSlice.test.ts
web/src/store/selectors.test.ts
```

Required frontend assertions:

- `UiEventFrame.eventOrdinal` is preserved on normalized entities.
- first ordinal does not change when the same tool entity is updated.
- selected-run timeline selector sorts by first ordinal, not by kind.
- timestamp helper chooses expected timestamps for message/tool/bash/raw-frame payloads.

Example selector test:

```ts
it('orders interleaved thinking, tool, and message by first ordinal', () => {
  const state = seedDashboardState([
    entity('ClawMessage', 'm1', { runId: 'run-1', text: 'done' }, { firstOrdinal: 30 }),
    entity('ClawToolExecution', 'call_1', { runId: 'run-1' }, { firstOrdinal: 20, lastOrdinal: 25 }),
    entity('ClawThinking', 't1', { runId: 'run-1', text: 'plan' }, { firstOrdinal: 10 }),
  ]);

  expect(selectTimelineForRun(state, 'run-1').map((e) => e.kind)).toEqual([
    'ClawThinking',
    'ClawToolExecution',
    'ClawMessage',
  ]);
});
```

### Component and Storybook tests

Add stories or update existing stories for:

```text
web/src/components/molecules/ThinkingCard/ThinkingCard.stories.tsx
web/src/components/molecules/ToolCard/ToolCard.stories.tsx
web/src/components/organisms/Timeline/Timeline.stories.tsx
web/src/components/organisms/DashboardShell/DashboardShell.stories.tsx
```

Required scenarios:

- thinking markdown with a list and fenced SQL code block;
- tool call card with JSON arguments and long SQL result;
- interleaved timeline fixture: thinking → tool → thinking → tool result → final message;
- debug pane open with long code block in timeline, proving no overlap.

### Manual validation

Run:

```bash
cd /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw
cd web && pnpm typecheck && pnpm test -- src/ws
cd .. && go test ./internal/dashboard ./internal/api
```

Start fullstack:

```bash
devctl up --force --timeout 900s
```

Open:

```text
http://127.0.0.1:5173
```

Start or replay an inventory reorder preset. Validate visually:

- thinking blocks are expanded and markdown-rendered;
- each card header has date/time;
- tool card arguments show `sqlite3 ...` commands;
- tool results are in the same card as the matching tool call;
- final assistant messages appear after the relevant tool results;
- raw frames are hidden unless developer/debug mode is enabled;
- opening the debug pane shrinks the main timeline instead of covering it;
- long SQL/code blocks are readable and horizontally scroll inside their card.

## API and file reference

### Backend API endpoints

| Endpoint | Purpose |
|---|---|
| `GET /api/dashboard/ws` | Protobuf JSON WebSocket stream. |
| `GET /api/dashboard/sessions/{id}` | Snapshot for a run/dashboard session. |
| `POST /api/dashboard/sessions` | Start an ad-hoc dashboard run. |
| `GET /api/dashboard/presets` | List materializable presets. |
| `POST /api/dashboard/presets/{presetId}/preview` | Render prompt preview. |
| `POST /api/dashboard/presets/{presetId}/start` | Materialize preset and start a dashboard run. |

### Backend implementation files

| File | Why it matters |
|---|---|
| `internal/dashboard/frame_mapper.go` | Maps pi RPC frames to typed dashboard events; fix `args` handling here. |
| `internal/dashboard/projector.go` | Groups events into timeline entities and UI upserts. |
| `internal/dashboard/ws_proto.go` | Local protobuf WebSocket adapter and source of `eventOrdinal` frames. |
| `internal/dashboard/observer.go` | Runtime-to-dashboard bridge. |
| `proto/claw/dashboard/v1/dashboard.proto` | Protobuf source of dashboard events/entities. |
| `internal/runtime/runtime.go` | RPC mode execution path and default pi mode. |
| `internal/api/dashboard.go` | Dashboard HTTP/WebSocket mounting. |
| `internal/api/dashboard_presets.go` | Preset API start/preview/list handlers. |

### Frontend implementation files

| File | Why it matters |
|---|---|
| `web/src/App.tsx` | Currently derives timeline in kind order; replace with selector. |
| `web/src/store/dashboardSlice.ts` | Normalized entity storage; preserve ordinals here. |
| `web/src/types/dashboard.ts` | View `TimelineEntity` type; add order metadata. |
| `web/src/ws/wsManager.ts` | Decodes live protobuf frames; source of UI event ordinals. |
| `web/src/ws/uiEventMapping.ts` | Converts `UiEventFrame` payloads to view entities. |
| `web/src/ws/snapshotMapping.ts` | Converts snapshot entities to view entities. |
| `web/src/components/organisms/Timeline/Timeline.tsx` | Renders ordered entity list. |
| `web/src/components/molecules/ThinkingCard/ThinkingCard.tsx` | Render thinking markdown and default expanded. |
| `web/src/components/molecules/ToolCard/ToolCard.tsx` | Show arguments/results in one grouped card. |
| `web/src/components/atoms/CollapsibleCode/CollapsibleCode.css` | Fix code block readability. |
| `web/src/components/organisms/DebugPane/DebugPane.css` | Remove fixed overlap behavior. |
| `web/src/components/organisms/DashboardShell/DashboardShell.css` | Add `min-width: 0` and layout shrink support. |

## Definition of done

This ticket is complete when:

- the selected-run timeline renders entities in true interleaved order using ordinal/timestamp metadata;
- thinking blocks are markdown-rendered and expanded by default;
- every block has a readable date/time header;
- tool call arguments and results are visible in one grouped card per `toolCallId`;
- long code blocks are readable, not underlined, and do not force layout overlap;
- `Show raw frames` is renamed or moved into an explicit developer/debug control with clear helper text;
- the debug pane no longer overlays the main timeline on desktop;
- tests cover the ordering, tool `args` mapping, markdown thinking, and layout-critical fixtures;
- validation has been run against either the real inventory reorder run or a checked-in replay fixture based on it.
