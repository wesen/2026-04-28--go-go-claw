---
Title: Timeline Debuggability and Export Implementation Guide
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
    - Path: ../../../../../../../../../2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/internal/webchat/sessionstream/sessionstream_debug.go
      Note: Reference implementation for debug/export/reconcile routes
    - Path: ../../../../../../../../../2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/web/src/app/ExportActions.tsx
      Note: Reference export menu UI pattern
    - Path: ../../../../../../../../../2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/web/src/ws/streamDebug.ts
      Note: Reference frontend stream recorder and debug SQLite upload flow
    - Path: internal/api/dashboard.go
      Note: Current dashboard session and WebSocket API to extend with export routes
    - Path: internal/dashboard/frame_mapper.go
      Note: Backend RPC-to-dashboard mapping to inspect when tool args/results are missing
    - Path: internal/dashboard/projector.go
      Note: Projection layer that builds durable timeline entities and ordinals
    - Path: web/src/components/molecules/ToolCard/ToolCard.tsx
      Note: Current tool-call/result renderer that needs stronger call/result identity and structured output sections
    - Path: web/src/components/organisms/Timeline/Timeline.tsx
      Note: Current entity-kind switch where wrapper metadata should be passed into cards
    - Path: web/src/ws/debugFrames.ts
      Note: Existing small debug-frame mapper to expand into full frontend stream observability
    - Path: web/src/ws/wsManager.ts
      Note: Frontend WebSocket lifecycle where stream debug recording should be added
ExternalSources: []
Summary: Design and implementation guide for improving Claw timeline tool-call readability and adding end-to-end debug/export observability.
LastUpdated: 2026-05-14T18:30:00-04:00
WhatFor: 'Use this when implementing the next dashboard UX/debuggability pass: visible tool-call/result pairing, entity IDs, frontend stream recording, per-run artifact downloads, and full debug ZIP export.'
WhenToUse: Read before touching ToolCard, Timeline, DebugPane, WebSocket mapping, dashboard API exports, preset artifact layout, or sessionstream hydration/debug tooling.
---


# Timeline Debuggability and Export Implementation Guide

## Executive summary

The dashboard timeline is now materially better than the first version: it uses sessionstream ordinals, hydrates from protobuf snapshots, renders thinking as markdown, keeps debug panes out of the way, and no longer depends on legacy polling or Claw-local WebSocket wrappers. However, the screenshots from the latest review show that the user still cannot confidently answer three basic questions while reading a run:

1. **What tool was called?**
2. **What exact arguments did the agent pass?**
3. **Which output belongs to which tool call, and how can I debug the underlying frames/files if the card looks wrong?**

This guide designs the next pass. It is written for a new intern who has not worked on Claw before. It explains the backend event flow, protobuf/sessionstream contracts, current frontend rendering path, the observed UX defects, and the concrete implementation plan for a more debuggable timeline.

The desired end state is not only a prettier card. The desired end state is **end-to-end observability**:

- timeline cards show stable entity IDs and correlation IDs;
- tool calls and tool results are visually paired;
- raw/structured/debug representations are available per card;
- frontend WebSocket traffic can be recorded and exported;
- backend can export timeline JSON/YAML, session JSONL, runtime RPC events, hydration SQLite, preset input/output SQLite databases, prompt/materialization metadata, and a ZIP containing all evidence;
- the UI exposes these artifacts through a small macOS1-style export menu;
- the implementation reuses the better ideas from CoinVault/web-chat without coupling Claw to CoinVault-specific chat concepts.

## What the screenshots tell us

The user supplied two screenshots:

- `/tmp/pi-clipboard-115c4a9a-8c37-4667-b3b7-f639d9184a62.png`
- `/tmp/pi-clipboard-6f8965f8-91a9-4d2b-9b0d-5698a649f338.png`

The visual interpretation is:

- Tool cards are too quiet. A tiny `bash completed` header does not make it obvious that this is a tool call.
- Tool results are visible, but not understandable. The UI shows a generic `Result` code block without enough command context, exit metadata, stdout/stderr separation, or a stable call/result identity.
- A later `TOOLRESULT`-looking block reads like normal assistant prose, not like a structured tool result. That makes it unclear whether it is a model summary, a raw frame, or a rendered tool output.
- ASCII tables and SQL output are trapped inside compact code blocks with horizontal scrollbars. This is faithful to stdout, but poor for comprehension.
- Markdown styling appears to leak into content that should be treated as tool output. Output values should preserve whitespace and use monospace rendering; agent prose should use markdown.
- There is no visible entity ID, event ordinal, tool call ID, raw frame ID, or deeplink. A developer cannot point to “the broken card” without taking a screenshot.
- The user wants a way to download everything needed to debug a run: timeline export, session JSONL, SQLite databases, frontend WebSocket events, backend runtime/RPC events, and a ZIP bundle.

The design below treats these as one problem: **make every visible timeline card explain what it is and make every visible card traceable back to durable evidence.**

## System map for a new intern

Claw dashboard has four layers:

1. **Preset/run materialization** creates run directories with input/output databases and prompt artifacts.
2. **Runtime observer** watches pi/agent execution and turns stdout/RPC frames into dashboard domain events.
3. **sessionstream** stores and fans out projected entities through protobuf snapshots and WebSocket UI events.
4. **React frontend** maps protobuf wire messages into Redux timeline entities and renders cards.

High-level flow:

```text
Preset API / manual dashboard start
        |
        v
internal/runtime.Service starts pi/agent process
        |
        v
runtime observer receives stdout/stderr/RPC JSON frames
        |
        v
internal/dashboard/frame_mapper.go maps RPC frames
        |
        v
claw.dashboard.v1 domain events
        |
        v
sessionstream.Hub
  - command handling
  - timeline projection
  - UI projection
  - hydration SQLite store
  - WebSocket fanout
        |
        v
/api/dashboard/ws protobuf JSON ServerFrame stream
        |
        v
web/src/ws/wsManager.ts
  - decode ServerFrame
  - map SnapshotEntity / UiEventFrame
  - dispatch Redux upserts
        |
        v
web/src/App.tsx sorts by ordinal/time
        |
        v
Timeline renders MessageCard / ThinkingCard / ToolCard / RawFrameCard
```

### Important repository roots

The Claw repo lives here:

```text
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw
```

The generic sessionstream library used by Claw, Pinocchio web-chat, and CoinVault/GEC lives here:

```text
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/sessionstream
```

The CoinVault/web-chat observability implementation to study lives here:

```text
/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag
```

## Current Claw files you need to understand

### Protobuf contracts

- `proto/claw/dashboard/v1/dashboard.proto`
  - Defines Claw dashboard commands, domain events, UI event payloads, and projected entity payloads.
  - Important entity payloads:
    - `ClawRunEntity`
    - `ClawMessageEntity`
    - `ClawThinkingEntity`
    - `ClawToolExecutionEntity`
    - `ClawRawFrameEntity`

- `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts`
  - Generated TypeScript protobuf types.
  - Do not edit manually.

- `internal/pb/proto/claw/dashboard/v1/dashboard.pb.go`
  - Generated Go protobuf types.
  - Do not edit manually.

- `web/src/pb/external/sessionstream/transport_pb.ts`
  - Generated sessionstream transport types:
    - `ClientFrame`
    - `ServerFrame`
    - `SnapshotFrame`
    - `SnapshotEntity`
    - `UiEventFrame`

### Backend projection and streaming

- `internal/dashboard/service.go`
  - Builds `sessionstream.Hub`.
  - Installs schema registry, hydration store, projections, and generic `sessionstream/transport/ws.Server`.

- `internal/dashboard/frame_mapper.go`
  - Converts pi RPC JSON frames into Claw dashboard domain events.
  - This is the first place to inspect when a tool call is missing arguments or results.

- `internal/dashboard/projector.go`
  - Projects domain events into durable timeline entities.
  - This is where tool start/update/end events become `ClawToolExecutionEntity`.

- `internal/api/dashboard.go`
  - Exposes:
    - `POST /api/dashboard/sessions`
    - `GET /api/dashboard/sessions/{id}`
    - `POST /api/dashboard/sessions/{id}/stop`
    - `POST /api/dashboard/sessions/{id}/abort`
    - `GET /api/dashboard/ws`

- `internal/api/dashboard_presets.go`
  - Exposes preset list/detail/preview/start endpoints.
  - Preset start is how most demo runs are created.

### Frontend mapping and state

- `web/src/ws/wsManager.ts`
  - Opens `/api/dashboard/ws`.
  - Sends a generated protobuf JSON subscribe frame.
  - Receives generated protobuf JSON server frames.
  - Records a small in-memory debug summary today.

- `web/src/ws/snapshotMapping.ts`
  - Maps sessionstream `SnapshotEntity` into frontend view entities.
  - Converts bigint/string ordinals into numbers for Redux/view use.

- `web/src/ws/uiEventMapping.ts`
  - Maps live `UiEventFrame` payloads into the same frontend entity shape.

- `web/src/store/dashboardSlice.ts`
  - Stores runs, selected run, timeline entities, debug frames, and WebSocket status.

- `web/src/App.tsx`
  - Selects timeline entities for the selected run.
  - Sorts by sessionstream ordinal, then timestamp, then fallback kind order.

### Frontend rendering

- `web/src/components/organisms/Timeline/Timeline.tsx`
  - Switches on entity kind and renders the correct card.

- `web/src/components/molecules/ToolCard/ToolCard.tsx`
  - Current tool call/result renderer.
  - It formats JSON arguments and tries to extract text from JSON `content` arrays.
  - It does not yet show enough identity/correlation/debug metadata.

- `web/src/components/atoms/CollapsibleCode/CollapsibleCode.tsx`
  - Current code/output truncation and expansion component.
  - This is where wrap/copy/fullscreen/table-view affordances can be added.

- `web/src/components/organisms/DebugPane/DebugPane.tsx`
  - Shows transport/debug frame summaries.
  - Should become the home for developer-only stream recording controls.

## Current CoinVault/web-chat observability to reuse conceptually

CoinVault/web-chat already has stronger observability. Do not copy it blindly, because its domain model is conversation/turn oriented, while Claw is run/preset/tool oriented. But copy the pattern.

### Backend references

- `/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/internal/webchat/sessionstream/sessionstream_server.go`
  - Constructs a canonical server with:
    - sessionstream hydration store;
    - generic WebSocket transport;
    - optional `StreamDebugRecorder`;
    - pipeline observer;
    - transport observer.

- `/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/internal/webchat/sessionstream/sessionstream_debug.go`
  - Implements debug routes:
    - `GET /api/debug/sessions/{sessionID}/records`
    - `GET /api/debug/sessions/{sessionID}/pipeline`
    - `GET /api/debug/sessions/{sessionID}/transport`
    - `GET /api/debug/sessions/{sessionID}/geppetto`
    - `GET /api/debug/sessions/{sessionID}/reconcile`
    - `POST /api/debug/sessions/{sessionID}/reconcile/upload`
  - Exports timeline entities and turns for reconciliation.
  - Builds a downloadable SQLite reconciliation DB.

### Frontend references

- `/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/web/src/ws/streamDebug.ts`
  - Records frontend WebSocket lifecycle, raw frames, parsed frames, snapshots, and UI event mutations.
  - Stores data in memory, gated by localStorage.
  - Exposes `window.__coinvaultStreamDebug` for console debugging.
  - Can upload frontend records to backend and receive a SQLite debug DB.

- `/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/web/src/app/ExportActions.tsx`
  - Provides an `Export` menu with timeline JSON, turns JSON/YAML/minitrace, full export JSON, enable stream debug, and debug SQLite download.

- `/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/web/src/ws/debugFrames.ts`
  - Converts sessionstream `ServerFrame` into a normalized debug frame.
  - Keeps the debug object richer than the user-facing card.

The Claw version should have equivalent ideas but different nouns:

| CoinVault/web-chat term | Claw term |
|---|---|
| conversation/session ID | run ID / sessionstream session ID |
| turn store | preset run artifacts and runtime RPC event store |
| chat timeline entity | Claw dashboard timeline entity |
| Geppetto/provider record | pi RPC frame / runtime event |
| reconcile SQLite | Claw run debug SQLite / ZIP bundle |

## Diagnosis: why tool calls still feel missing

The current `ToolCard` receives a `ClawToolExecutionEntity` payload with these important fields:

- `toolCallId`
- `runId`
- `toolName`
- `status`
- `input`
- `result`
- `startedAtMs`
- `finishedAtMs`
- `durationMs`

But the component currently renders roughly:

```tsx
<header>
  dot + toolName + status + timestamp + duration
</header>

if input:
  label "Arguments"
  CollapsibleCode(formatJson(input))

if result:
  label "Result"
  CollapsibleCode(formatToolResult(result))
```

That is technically correct but visually weak. It loses important user context:

- The tool call ID is hidden.
- The timeline entity ID is hidden.
- The event ordinal range is hidden.
- The command summary is hidden inside a code block.
- The result type is not explained.
- stdout/stderr/exit code are not separated.
- The card does not tell the user whether this is an input, partial result, final result, or model summary.
- The card is not linked to raw frames, session JSONL, runtime DB rows, or output DB artifacts.

In other words, the backend may have enough data, but the UI does not teach the user how to read it.

## UX target: every timeline card answers five questions

Every timeline card should answer these questions without requiring raw debug mode:

1. **What is this?**
   - Example: “Tool call #7: bash”.

2. **Where did it come from?**
   - Example: `entity=ClawToolExecution:tool-call-abc`, `ord=1532..1541`.

3. **What did the agent ask for?**
   - Example command preview: `sqlite3 /data/input.db "SELECT ..."`.

4. **What came back?**
   - Example: `stdout: 17 lines`, `stderr: empty`, `exit_code: 0`, `duration: 1.2s`.

5. **How do I export/debug it?**
   - Example buttons: `Copy`, `JSON`, `Raw frames`, `Download run ZIP`.

## Proposed visual design

### Timeline metadata strip

Add a small metadata strip to every timeline item. It should be visually quiet but copyable and consistent.

Example:

```text
[Tool #7] bash  succeeded  03:49:31 PM  1.2s
entity: ClawToolExecution/tool-call-abc   run: inventory-reorder...   ord: 1532..1541
```

For compact UI, display the second line only when:

- global “Show entity IDs” toggle is enabled;
- the card is hovered/focused;
- the user opens a per-card “Debug” disclosure.

Recommended props change:

```ts
export interface TimelineItemMeta {
  kind: EntityKind;
  id: string;
  firstOrdinal?: number;
  lastOrdinal?: number;
  sortTimeMs?: number;
}
```

Then pass the whole `TimelineEntity` into cards instead of only `payload`:

```tsx
function TimelineItem({ entity }: { entity: TimelineEntity }) {
  switch (entity.kind) {
    case 'ClawToolExecution':
      return <ToolCard entity={entity as TimelineEntityOf<'ClawToolExecution'>} />;
  }
}
```

This is better than passing `payload` alone because the entity wrapper contains the ordinals and stable entity ID.

### Tool card layout

Use a stronger, structured layout:

```text
┌──────────────────────────────────────────────────────────────────────────┐
│ ⚙ Tool call #7  bash  succeeded                              1.2s       │
│ call_id: call_abc123  entity: ClawToolExecution/call_abc123  ord: 42..45 │
├──────────────────────────────────────────────────────────────────────────┤
│ Command                                                                  │
│ sqlite3 /data/input.db ".schema"                                        │
├──────────────────────────────────────────────────────────────────────────┤
│ Result summary                                                           │
│ stdout: 17 lines   stderr: empty   exit: 0   bytes: 1834                 │
├──────────────────────────────────────────────────────────────────────────┤
│ [Summary] [Table] [Stdout] [Stderr] [Raw JSON]                           │
│ ...                                                                      │
└──────────────────────────────────────────────────────────────────────────┘
```

The first implementation does not need tabs if that is too much. It can use disclosure sections:

- `Command`
- `Arguments JSON`
- `Stdout`
- `Stderr`
- `Raw result JSON`
- `Debug metadata`

### Tool result parsing model

Current `formatToolResult(raw)` extracts text from MCP-style result payloads:

```json
{
  "content": [
    { "type": "text", "text": "..." }
  ]
}
```

Extend this into a parser that returns a structured view model, not a string.

Pseudocode:

```ts
type ToolResultView = {
  raw: string;
  parsed?: unknown;
  contentText: string;
  contentBlocks: Array<{ type: string; text?: string; json?: unknown }>;
  stdout?: string;
  stderr?: string;
  exitCode?: number;
  rowCount?: number;
  lineCount: number;
  detectedFormat: 'json' | 'mcp-content' | 'ascii-table' | 'sql' | 'plain-text';
};

function parseToolResult(raw: string): ToolResultView {
  const parsed = tryParseJson(raw);
  if (!parsed) return parsePlainText(raw);

  if (Array.isArray(parsed.content)) {
    return parseMCPContentResult(raw, parsed);
  }

  if ('stdout' in parsed || 'stderr' in parsed || 'exit_code' in parsed) {
    return parseProcessResult(raw, parsed);
  }

  return {
    raw,
    parsed,
    contentText: JSON.stringify(parsed, null, 2),
    contentBlocks: [],
    lineCount: countLines(raw),
    detectedFormat: 'json',
  };
}
```

Keep this parser in a testable file:

```text
web/src/components/molecules/ToolCard/toolResultParsing.ts
web/src/components/molecules/ToolCard/toolResultParsing.test.ts
```

### Arguments parsing model

Tool arguments should also become structured:

```ts
type ToolArgumentsView = {
  raw: string;
  parsed?: unknown;
  command?: string;
  cwd?: string;
  timeoutMs?: number;
  summary: string;
};

function parseToolArguments(toolName: string, raw: string): ToolArgumentsView {
  const parsed = tryParseJson(raw);
  if (!parsed) return { raw, summary: raw.slice(0, 120) };

  if (toolName === 'bash' && typeof parsed.command === 'string') {
    return {
      raw,
      parsed,
      command: parsed.command,
      cwd: parsed.cwd,
      timeoutMs: parsed.timeout_ms ?? parsed.timeoutMs,
      summary: parsed.command,
    };
  }

  return { raw, parsed, summary: summarizeJSON(parsed) };
}
```

The card header should show `summary`, not force the user to open JSON.

### Render outputs according to type

Do not use one renderer for every result.

Recommended first-pass behavior:

| Detected content | Default rendering | Secondary actions |
|---|---|---|
| short plain text | monospace block with wrap | copy, raw |
| long plain text | collapsed monospace block | show all, copy, download `.txt` |
| JSON object/array | pretty JSON | copy, download `.json` |
| MCP content array | extracted text by default | raw JSON disclosure |
| ASCII table | monospace initially; later real table | wrap toggle, copy |
| SQL output | monospace; recognize `.schema` | copy, full width |
| CSV/pipe rows | real table if safe | copy CSV/JSON |

Important rule:

- Agent prose and thinking may render as Markdown.
- Tool stdout/stderr must not render as Markdown by default.
- Tool stdout/stderr should preserve whitespace and be monospace.

## Export/debug target architecture

### Required export menu

Add an `Export` button near the run header, not buried in the debug pane. It should be visible whenever a run is selected.

Initial menu items:

```text
Export ▾
  Timeline JSON
  Timeline YAML
  Session JSONL
  Runtime RPC Events JSON
  Runtime RPC Events JSONL
  Frontend Stream Debug JSON
  Frontend Stream Debug SQLite
  Input DB
  Output DB
  Hydration DB
  Full Run ZIP
```

Only show unavailable artifacts as disabled with a tooltip, not as broken links.

Example disabled labels:

```text
Session JSONL unavailable — run was not launched with a session path
Input DB unavailable — run was not a preset run
Frontend Debug SQLite unavailable — enable stream debug first
```

### Backend export endpoints

Add a new backend file:

```text
internal/api/dashboard_exports.go
```

Mount routes in `internal/api/server.go` under the dashboard API group.

Proposed endpoints:

```text
GET /api/dashboard/sessions/{id}/export/timeline?format=json|yaml&download=true
GET /api/dashboard/sessions/{id}/export/session-jsonl
GET /api/dashboard/sessions/{id}/export/rpc-events?format=json|jsonl|sqlite
GET /api/dashboard/sessions/{id}/export/artifact/{name}
GET /api/dashboard/sessions/{id}/export/bundle.zip
POST /api/dashboard/sessions/{id}/debug/frontend/upload
```

Artifact names should be a strict enum, not arbitrary paths:

```text
input-db
output-db
prompt
preset-json
session-jsonl
hydration-db
runtime-output-db
```

Never implement:

```text
GET /api/dashboard/sessions/{id}/download?path=/any/file/on/disk
```

That would create a path traversal/security problem.

### Export response formats

Timeline JSON shape:

```json
{
  "schemaVersion": "claw.dashboard.export.v1",
  "runId": "inventory-reorder-v1-...",
  "sessionId": "inventory-reorder-v1-...",
  "snapshotOrdinal": "1699",
  "exportedAt": "2026-05-14T22:30:00Z",
  "entities": [
    {
      "kind": "ClawToolExecution",
      "id": "call_abc123",
      "createdOrdinal": "1532",
      "lastEventOrdinal": "1541",
      "tombstone": false,
      "payloadType": "claw.dashboard.v1.ClawToolExecutionEntity",
      "payload": {
        "toolCallId": "call_abc123",
        "toolName": "bash",
        "status": "succeeded"
      }
    }
  ]
}
```

Timeline YAML should be the same logical data in YAML, useful for reading on reMarkable and for filing issues.

Session JSONL should be the exact file if available:

```text
.claw-runs/.../preset-runs/{runId}/session.jsonl
```

Runtime RPC events should come from the runtime/preset `output.db` if that is where `rpc_events` currently lives for the run. The inventory evidence run used:

```text
.claw-runs/devctl/preset-runs/inventory-reorder-v1-20260514T194913.819471434/output.db
```

with table:

```text
rpc_events
```

### Full ZIP layout

The ZIP should be deterministic and easy to inspect.

Recommended layout:

```text
claw-debug-{runId}.zip
  manifest.json
  README.md
  timeline/
    snapshot.json
    snapshot.yaml
    entities.jsonl
  stream/
    server-frames.frontend.jsonl
    parsed-frames.frontend.jsonl
    frontend-debug.sqlite
  runtime/
    session.jsonl
    rpc-events.jsonl
    rpc-events.json
  artifacts/
    input.db
    output.db
    preset.json
    prompt.md
  hydration/
    sessionstream-hydration.db
  schemas/
    dashboard.proto
    transport.proto
```

`manifest.json` should explain every included and missing artifact:

```json
{
  "schemaVersion": "claw.dashboard.debugBundle.v1",
  "runId": "inventory-reorder-v1-...",
  "sessionId": "inventory-reorder-v1-...",
  "createdAt": "2026-05-14T22:30:00Z",
  "artifacts": [
    {
      "path": "timeline/snapshot.json",
      "kind": "timeline-snapshot",
      "available": true,
      "source": "sessionstream hydration store"
    },
    {
      "path": "runtime/session.jsonl",
      "kind": "session-jsonl",
      "available": false,
      "reason": "file not found"
    }
  ]
}
```

### Where backend can find artifacts

The current run entity already carries paths:

- `inputDbPath`
- `outputDbPath`
- `sessionPath`
- `prompt`
- `status`
- timestamps

If those are not enough, add explicit artifact fields to `ClawRunEntity` rather than guessing from run ID.

Artifact source table:

| Artifact | Source today | Export approach |
|---|---|---|
| timeline snapshot | sessionstream hydration store | `s.dashboard.Snapshot(ctx, sid)` |
| snapshot DB | dashboard SQLite path | expose if configured and safe |
| session JSONL | run/session path | send file if exists |
| input DB | `ClawRunEntity.inputDbPath` | send file if exists |
| output DB | `ClawRunEntity.outputDbPath` | send file if exists |
| prompt.md | preset run dir | send file if exists |
| preset.json | preset run dir | send file if exists |
| RPC events | output DB `rpc_events` table or runtime DB | query/export JSON/JSONL |
| frontend debug stream | browser memory uploaded by UI | store in returned SQLite/ZIP |

## Frontend stream debug design

Claw already has `web/src/ws/debugFrames.ts`, but it stores only small summaries in Redux. Add a dedicated frontend recorder inspired by CoinVault.

New file:

```text
web/src/ws/streamDebug.ts
```

Pseudocode:

```ts
export type ClawStreamDebugEntry = {
  id: number;
  timestamp: number;
  type: 'ws-lifecycle' | 'raw-ws' | 'parsed-frame' | 'snapshot' | 'ui-event' | 'redux-mutation';
  sessionId?: string;
  runId?: string;
  ordinal?: number;
  name?: string;
  size?: number;
  preview?: string;
  raw?: string;
  frame?: unknown;
  entity?: unknown;
};

const STORAGE_KEY = 'claw.debugStream';
const MAX_ENTRIES = 20000;
let nextId = 1;
let entries: ClawStreamDebugEntry[] = [];

export function streamDebugEnabled(): boolean {
  return localStorage.getItem(STORAGE_KEY) === '1';
}

export function toggleStreamDebug(): boolean {
  const next = !streamDebugEnabled();
  if (next) localStorage.setItem(STORAGE_KEY, '1');
  else localStorage.removeItem(STORAGE_KEY);
  return next;
}

export function recordStreamDebug(entry: Omit<ClawStreamDebugEntry, 'id' | 'timestamp'>) {
  if (!streamDebugEnabled()) return;
  entries.push({ ...entry, id: nextId++, timestamp: Date.now() });
  if (entries.length > MAX_ENTRIES) entries.splice(0, entries.length - MAX_ENTRIES);
}

export function downloadFrontendDebugJSON(runId: string) {
  downloadBlob(
    `claw-frontend-debug-${runId}.json`,
    'application/json',
    JSON.stringify({ runId, entries }, null, 2),
  );
}
```

Expose a console hook:

```ts
declare global {
  interface Window {
    __clawStreamDebug?: {
      entries: () => ClawStreamDebugEntry[];
      clear: () => void;
      enable: () => void;
      disable: () => void;
      toggle: () => boolean;
      downloadJSON: (runId?: string) => void;
      uploadSQLite: (runId?: string) => Promise<void>;
    };
  }
}
```

Wire it into `web/src/ws/wsManager.ts`:

```ts
recordLifecycle(sessionId, 'connect-start', { url });
recordRawWS(sessionId, raw);
recordParsedFrame(sessionId, frameType, frame);
recordSnapshotDebug(sessionId, snapshotOrdinal, entities);
recordUIEventDebug(sessionId, name, ordinal, entity);
```

Do not put all raw frames in Redux. Redux should remain the app state. The debug recorder can be in-memory and explicitly enabled.

## Backend debug SQLite design

For a Claw equivalent of CoinVault's reconcile SQLite, add a small debug package or file:

```text
internal/dashboard/debug_export.go
```

It should build a SQLite database in memory with tables like:

```sql
CREATE TABLE metadata (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE timeline_entities (
  kind TEXT NOT NULL,
  id TEXT NOT NULL,
  created_ordinal INTEGER NOT NULL,
  last_event_ordinal INTEGER NOT NULL,
  tombstone INTEGER NOT NULL,
  payload_type TEXT NOT NULL,
  payload_json TEXT NOT NULL,
  PRIMARY KEY (kind, id)
);

CREATE TABLE frontend_debug_entries (
  id INTEGER PRIMARY KEY,
  timestamp_ms INTEGER NOT NULL,
  type TEXT NOT NULL,
  session_id TEXT,
  ordinal INTEGER,
  name TEXT,
  payload_json TEXT NOT NULL
);

CREATE TABLE rpc_events (
  id INTEGER PRIMARY KEY,
  source_rowid INTEGER,
  event_type TEXT,
  ordinal INTEGER,
  payload_json TEXT NOT NULL
);

CREATE TABLE artifacts (
  name TEXT PRIMARY KEY,
  path TEXT,
  available INTEGER NOT NULL,
  reason TEXT
);
```

This database is for debugging, not production storage. Its purpose is to let a developer run:

```bash
sqlite3 claw-debug-run.sqlite '.tables'
sqlite3 claw-debug-run.sqlite 'select kind, id, created_ordinal, last_event_ordinal from timeline_entities order by created_ordinal;'
sqlite3 claw-debug-run.sqlite 'select type, count(*) from frontend_debug_entries group by type;'
```

## API implementation details

### Route mounting

In `internal/api/server.go`, add routes near the dashboard routes:

```go
mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/timeline", s.exportDashboardTimeline)
mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/session-jsonl", s.exportDashboardSessionJSONL)
mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/rpc-events", s.exportDashboardRPCEvents)
mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/artifact/{name}", s.exportDashboardArtifact)
mux.HandleFunc("GET /api/dashboard/sessions/{id}/export/bundle.zip", s.exportDashboardBundle)
mux.HandleFunc("POST /api/dashboard/sessions/{id}/debug/frontend/upload", s.uploadFrontendDebug)
```

### Snapshot export helper

Pseudocode:

```go
type TimelineExport struct {
    SchemaVersion   string                  `json:"schemaVersion" yaml:"schemaVersion"`
    RunID           string                  `json:"runId" yaml:"runId"`
    SessionID       string                  `json:"sessionId" yaml:"sessionId"`
    SnapshotOrdinal string                  `json:"snapshotOrdinal" yaml:"snapshotOrdinal"`
    ExportedAt      string                  `json:"exportedAt" yaml:"exportedAt"`
    Entities        []TimelineExportEntity  `json:"entities" yaml:"entities"`
}

type TimelineExportEntity struct {
    Kind             string `json:"kind" yaml:"kind"`
    ID               string `json:"id" yaml:"id"`
    CreatedOrdinal   string `json:"createdOrdinal" yaml:"createdOrdinal"`
    LastEventOrdinal string `json:"lastEventOrdinal" yaml:"lastEventOrdinal"`
    Tombstone        bool   `json:"tombstone" yaml:"tombstone"`
    PayloadType      string `json:"payloadType" yaml:"payloadType"`
    Payload          any    `json:"payload" yaml:"payload"`
}

func (s *Server) buildTimelineExport(ctx context.Context, id string) (TimelineExport, error) {
    snap, err := s.dashboard.Snapshot(ctx, sessionstream.SessionId(id))
    if err != nil { return TimelineExport{}, err }
    out := TimelineExport{...}
    for _, ent := range snap.Entities {
        out.Entities = append(out.Entities, TimelineExportEntity{
            Kind: ent.Kind,
            ID: ent.Id,
            CreatedOrdinal: strconv.FormatUint(ent.CreatedOrdinal, 10),
            LastEventOrdinal: strconv.FormatUint(ent.LastEventOrdinal, 10),
            Tombstone: ent.Tombstone,
            PayloadType: string(ent.Payload.ProtoReflect().Descriptor().FullName()),
            Payload: encodeProtoJSON(ent.Payload),
        })
    }
    return out, nil
}
```

### Safe artifact resolution

Do not trust user paths. Resolve artifacts from the run entity.

Pseudocode:

```go
type RunArtifacts struct {
    RunID       string
    InputDB     string
    OutputDB    string
    SessionJSONL string
    PromptMD    string
    PresetJSON  string
}

func (s *Server) resolveRunArtifacts(ctx context.Context, runID string) (RunArtifacts, error) {
    snap, err := s.dashboard.Snapshot(ctx, sessionstream.SessionId(runID))
    if err != nil { return RunArtifacts{}, err }

    run := findClawRunEntity(snap.Entities, runID)
    if run == nil { return RunArtifacts{}, fmt.Errorf("run entity not found") }

    out := RunArtifacts{
        RunID: runID,
        InputDB: cleanExistingFile(run.InputDbPath),
        OutputDB: cleanExistingFile(run.OutputDbPath),
        SessionJSONL: cleanExistingFile(run.SessionPath),
    }

    // For preset runs, prompt.md and preset.json are siblings of input.db/output.db.
    if out.OutputDB != "" {
        dir := filepath.Dir(out.OutputDB)
        out.PromptMD = cleanExistingFile(filepath.Join(dir, "prompt.md"))
        out.PresetJSON = cleanExistingFile(filepath.Join(dir, "preset.json"))
    }
    return out, nil
}
```

`cleanExistingFile` must:

- reject empty paths;
- call `filepath.Clean`;
- reject directories;
- reject paths outside configured run roots if a run root is available;
- return empty/missing rather than panic.

### ZIP creation pseudocode

```go
func (s *Server) exportDashboardBundle(w http.ResponseWriter, r *http.Request) {
    runID := strings.TrimSpace(r.PathValue("id"))
    timeline, err := s.buildTimelineExport(r.Context(), runID)
    artifacts, err := s.resolveRunArtifacts(r.Context(), runID)

    pr, pw := io.Pipe()
    zw := zip.NewWriter(pw)

    go func() {
        defer pw.Close()
        defer zw.Close()
        addJSON(zw, "manifest.json", buildManifest(...))
        addMarkdown(zw, "README.md", buildReadme(...))
        addJSON(zw, "timeline/snapshot.json", timeline)
        addYAML(zw, "timeline/snapshot.yaml", timeline)
        addJSONL(zw, "timeline/entities.jsonl", timeline.Entities)
        addFileIfExists(zw, "runtime/session.jsonl", artifacts.SessionJSONL)
        addFileIfExists(zw, "artifacts/input.db", artifacts.InputDB)
        addFileIfExists(zw, "artifacts/output.db", artifacts.OutputDB)
        addFileIfExists(zw, "artifacts/prompt.md", artifacts.PromptMD)
        addFileIfExists(zw, "artifacts/preset.json", artifacts.PresetJSON)
        addString(zw, "schemas/dashboard.proto", embeddedDashboardProto)
        addString(zw, "schemas/transport.proto", embeddedTransportProto)
    }()

    filename := "claw-debug-" + safeFilenamePart(runID) + ".zip"
    w.Header().Set("Content-Type", "application/zip")
    w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
    io.Copy(w, pr)
}
```

For first implementation, it is acceptable to build the ZIP in memory with a `bytes.Buffer` if the artifacts are small. Prefer streaming if including SQLite databases from real runs.

## Frontend implementation plan

### 1. Pass entity metadata into cards

Change `Timeline.tsx` so cards receive entity metadata.

Before:

```tsx
case 'ClawToolExecution':
  return <ToolCard payload={entity.payload as any} />;
```

After:

```tsx
case 'ClawToolExecution':
  return <ToolCard entity={entity as ToolTimelineEntity} showIds={showEntityIds} />;
```

Add `showEntityIds` to `TimelineProps`:

```ts
export interface TimelineProps {
  entities: TimelineEntity[];
  showRawFrames?: boolean;
  showEntityIds?: boolean;
}
```

### 2. Add a reusable entity metadata component

New file:

```text
web/src/components/molecules/TimelineEntityMeta/TimelineEntityMeta.tsx
```

Pseudocode:

```tsx
export function TimelineEntityMeta({ entity }: { entity: TimelineEntity }) {
  return (
    <div className="timeline-entity-meta">
      <button onClick={() => copy(`${entity.kind}:${entity.id}`)}>copy id</button>
      <code>{entity.kind}/{entity.id}</code>
      {entity.firstOrdinal ? <code>ord {entity.firstOrdinal}..{entity.lastOrdinal}</code> : null}
    </div>
  );
}
```

Style with macOS1 tokens:

```css
.timeline-entity-meta {
  font-family: Monaco, "Courier New", monospace;
  font-size: 10px;
  color: var(--hc-color-muted);
  border-top: 1px dotted var(--hc-color-border);
  padding-top: 4px;
}
```

### 3. Redesign ToolCard

New component structure:

```text
ToolCard/
  ToolCard.tsx
  ToolCard.css
  toolArgumentsParsing.ts
  toolArgumentsParsing.test.ts
  toolResultParsing.ts
  toolResultParsing.test.ts
```

ToolCard should render:

- strong header: icon/name/status/duration;
- call ID and entity ID metadata;
- command preview when tool is bash;
- arguments JSON disclosure;
- result summary;
- output sections;
- raw JSON disclosure;
- copy/download actions.

Pseudocode:

```tsx
export function ToolCard({ entity, showIds }: Props) {
  const payload = entity.payload;
  const args = parseToolArguments(payload.toolName, payload.input ?? '');
  const result = parseToolResult(payload.result ?? '');

  return (
    <article className="tool-card tool-card--prominent">
      <header className="tool-card__header">
        <span className="tool-card__icon">⚙</span>
        <div>
          <div className="tool-card__title">Tool call: {payload.toolName || 'unknown'}</div>
          <div className="tool-card__subtitle">{args.summary}</div>
        </div>
        <RunStatusPill status={payload.status || 'idle'} />
      </header>

      <ToolSummary payload={payload} args={args} result={result} />

      {args.command ? <CommandPreview command={args.command} /> : null}
      <Disclosure title="Arguments JSON"><CollapsibleCode code={formatJSON(args.parsed ?? args.raw)} /></Disclosure>
      <ToolResultSections result={result} />

      {showIds ? <TimelineEntityMeta entity={entity} /> : null}
    </article>
  );
}
```

### 4. Add run export actions

New component:

```text
web/src/components/molecules/RunExportMenu/RunExportMenu.tsx
```

Place it in the run header:

```tsx
<RunHeader ...>
  <RunExportMenu runId={selectedRunId} />
</RunHeader>
```

Export URL builder:

```text
web/src/services/exportUrls.ts
```

Pseudocode:

```ts
export function dashboardSessionExportBaseUrl(runId: string): string {
  return `/api/dashboard/sessions/${encodeURIComponent(runId)}/export`;
}

export function dashboardExportUrls(runId: string) {
  const base = dashboardSessionExportBaseUrl(runId);
  return {
    timelineJSON: `${base}/timeline?format=json&download=true`,
    timelineYAML: `${base}/timeline?format=yaml&download=true`,
    sessionJSONL: `${base}/session-jsonl`,
    rpcEventsJSONL: `${base}/rpc-events?format=jsonl&download=true`,
    inputDB: `${base}/artifact/input-db`,
    outputDB: `${base}/artifact/output-db`,
    bundleZIP: `${base}/bundle.zip`,
  };
}
```

### 5. Add stream debug controls

In the export menu or debug pane:

- Enable stream debug
- Disable stream debug
- Clear frontend debug records
- Download frontend debug JSON
- Upload/download frontend debug SQLite

Keep developer-only controls grouped. Do not make normal users stare at raw frames by default.

## Backend implementation plan

### Step A: Add export route skeleton

Create:

```text
internal/api/dashboard_exports.go
```

Implement:

- path parsing;
- safe filename helper;
- timeline JSON export;
- timeline YAML export if YAML dependency already exists or can be added intentionally.

If adding a new YAML dependency is undesirable, start with JSON and JSONL, then add YAML using an existing dependency or a small internal encoder later. The user requested YAML/JSON, so document any deferred YAML clearly if not completed in the first commit.

### Step B: Resolve run artifacts from run entity

Implement helper:

```go
func (s *Server) dashboardRunEntity(ctx context.Context, runID string) (*dashboardv1.ClawRunEntity, error)
```

This helper should scan snapshot entities for the `ClawRunEntity` matching the run ID.

### Step C: Implement file downloads

Implement only enum-based artifact downloads.

Pseudocode:

```go
func (s *Server) exportDashboardArtifact(w http.ResponseWriter, r *http.Request) {
    runID := r.PathValue("id")
    name := r.PathValue("name")
    artifacts, err := s.resolveRunArtifacts(r.Context(), runID)
    path, filename, contentType, ok := artifacts.ByName(name)
    if !ok { writeErrText(w, http.StatusNotFound, "artifact not available"); return }
    serveDownload(w, r, path, filename, contentType)
}
```

### Step D: Implement ZIP bundle

Use `archive/zip` and the artifact resolver.

Include missing-artifact manifest rows rather than failing the whole ZIP because one optional artifact is absent.

### Step E: Implement frontend debug upload

Request body:

```json
{
  "schemaVersion": "claw.frontendDebug.v1",
  "records": [
    {
      "id": 1,
      "timestamp": 1770000000000,
      "type": "raw-ws",
      "sessionId": "run-1",
      "ordinal": 12,
      "raw": "{...}"
    }
  ]
}
```

Response:

- initially: downloadable SQLite file;
- later: include in full ZIP if frontend records were uploaded into a temporary/session cache.

Do not persist frontend debug uploads forever. Treat them as an immediate reconciliation artifact unless the user explicitly requests retention.

## Data contracts to add or adjust

### Option 1: no protobuf changes

Use existing `TimelineEntity` wrapper fields and existing `ClawToolExecutionEntity` fields. This is likely enough for the first pass.

Pros:

- fastest;
- no codegen;
- no backend projection change.

Cons:

- if the tool result lacks structured stdout/stderr/exit code, frontend can only infer.

### Option 2: enrich `ClawToolExecutionEntity`

If frame mapping can recover process metadata, add fields:

```protobuf
message ClawToolExecutionEntity {
  string tool_call_id = 1;
  string run_id = 2;
  string tool_name = 3;
  string status = 4;
  string input = 5;
  string result = 6;
  int64 started_at_ms = 7;
  int64 finished_at_ms = 8;
  int64 duration_ms = 9;

  // Proposed additions:
  string stdout = 10;
  string stderr = 11;
  int32 exit_code = 12;
  string result_type = 13;
  int64 result_bytes = 14;
}
```

Only do this if the backend source frames actually contain these fields. Do not invent empty proto fields just for aesthetics.

## Testing plan

### Backend tests

Add tests in:

```text
internal/api/dashboard_exports_test.go
```

Test cases:

- timeline JSON export includes entity IDs and ordinals;
- timeline YAML export includes same logical values;
- artifact enum rejects unknown names;
- artifact download does not allow path traversal;
- bundle ZIP includes `manifest.json` and `timeline/snapshot.json`;
- missing optional files appear in manifest but do not fail ZIP generation;
- frontend debug upload returns SQLite with expected tables.

### Frontend unit tests

Add tests:

```text
web/src/components/molecules/ToolCard/toolArgumentsParsing.test.ts
web/src/components/molecules/ToolCard/toolResultParsing.test.ts
web/src/services/exportUrls.test.ts
web/src/ws/streamDebug.test.ts
```

Test cases:

- bash args extract command summary;
- MCP content array extracts text;
- invalid JSON remains plain text;
- stdout/stderr result shape is split correctly;
- stream debug only records when enabled;
- max record cap is enforced;
- export URLs encode run IDs.

### Storybook fixtures

Extend:

```text
web/src/components/molecules/ToolCard/ToolCard.stories.tsx
web/src/components/organisms/Timeline/Timeline.stories.tsx
```

Stories:

- `BashWithCommandPreview`
- `BashWithStdoutAndStderr`
- `MCPContentArrayResult`
- `LongAsciiTable`
- `ToolCardWithEntityIds`
- `InterleavedTimelineWithIds`
- `ExportMenuOpen`

### Browser smoke

Use existing run:

```text
inventory-reorder-v1-20260514T194913.819471434
```

Manual smoke checklist:

- select the run;
- enable `Show entity IDs`;
- find a bash tool card;
- confirm command preview is visible;
- confirm call ID/entity ID/ordinal range is visible;
- copy the entity ID;
- open raw JSON for the same card;
- download timeline JSON;
- download output DB;
- download full ZIP;
- unzip and confirm manifest plus timeline plus DB files exist.

## Security and safety constraints

- Never expose arbitrary filesystem paths from query parameters.
- Only export files referenced by a run entity or known sibling files in a preset run directory.
- Prefer absolute internal paths on the backend, but never display full host-sensitive paths by default in the normal UI.
- A debug export can include paths because it is a developer artifact; mark it as such.
- If Claw grows multi-user auth, export routes must enforce the same run/session authorization as WebSocket snapshots.
- Limit frontend debug upload size, for example 25 MB compressed or 50,000 records.
- Avoid storing debug uploads long term unless a ticket explicitly requires retention.

## Suggested commit sequence for the intern

1. **Commit 1: visible entity metadata**
   - Pass `TimelineEntity` wrappers into cards.
   - Add `TimelineEntityMeta`.
   - Add `Show entity IDs` toggle.
   - Add Storybook fixture.

2. **Commit 2: structured tool card parsing**
   - Add tool arguments/result parsers.
   - Redesign `ToolCard` layout.
   - Add parser tests and stories.

3. **Commit 3: frontend stream debug recorder**
   - Add `web/src/ws/streamDebug.ts`.
   - Wire into `wsManager.ts`.
   - Add console hook and download JSON.

4. **Commit 4: backend timeline export endpoints**
   - Add `dashboard_exports.go`.
   - Implement timeline JSON/YAML.
   - Add tests.

5. **Commit 5: artifact downloads and ZIP**
   - Resolve artifacts from run entity.
   - Add artifact enum endpoints.
   - Add ZIP bundle.
   - Add tests.

6. **Commit 6: export menu UI**
   - Add `RunExportMenu`.
   - Wire to run header.
   - Add Storybook and browser smoke.

7. **Commit 7: diary/changelog/docs**
   - Update this ticket diary.
   - Relate modified files with `docmgr doc relate`.
   - Run `docmgr doctor`.

## Validation commands

Run after each significant commit:

```bash
go test ./...
cd web && pnpm typecheck
cd web && pnpm test -- src/ws
cd web && pnpm test -- ToolCard
cd web && pnpm build
cd web && pnpm build-storybook
```

Run before closing the ticket:

```bash
CLAW_DEVCTL_DOCKER_BUILD=0 devctl up --force --timeout 900s
```

Then manually test the inventory reorder run in the browser.

## Definition of done

This work is done when a developer can file a bug with one ZIP and one copied entity ID, and another developer can reproduce the timeline evidence without asking for screenshots.

Concrete acceptance criteria:

- Tool cards show a clear call/result identity.
- Tool cards show command preview for bash calls.
- Tool result sections distinguish arguments, result text, raw JSON, and metadata.
- Timeline can show entity IDs and ordinal ranges.
- Frontend can record raw/parsed WebSocket debug entries when enabled.
- The run header has an export menu.
- Timeline JSON and YAML downloads work.
- Session JSONL download works when the file exists.
- Input/output DB downloads work for preset runs.
- Full ZIP contains manifest, timeline export, available DBs, available session JSONL, and schemas.
- Tests cover parsers, URL builders, and backend export handlers.
- Browser smoke against `inventory-reorder-v1-20260514T194913.819471434` confirms the UX is understandable.

## Appendix: minimal first-pass UI copy

Use explicit words. Avoid ambiguous labels.

Better labels:

- `Tool call: bash`
- `Command`
- `Arguments JSON`
- `Result text`
- `Raw result JSON`
- `Show entity IDs`
- `Download timeline JSON`
- `Download full debug ZIP`
- `Enable frontend stream recording`

Avoid:

- `Result` by itself;
- `TOOLRESULT` as a user-facing label;
- `Show raw frames` without explaining what kind of frames;
- hidden IDs that require opening DevTools.

