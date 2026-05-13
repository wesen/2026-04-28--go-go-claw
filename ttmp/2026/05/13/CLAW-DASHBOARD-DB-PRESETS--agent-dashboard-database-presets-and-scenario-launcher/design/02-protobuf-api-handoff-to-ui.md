---
Title: Protobuf Preset API Handoff to UI
Ticket: CLAW-DASHBOARD-DB-PRESETS
Status: active
Topics:
  - dashboard
  - presets
  - protobuf
  - frontend
  - api
DocType: design
Intent: implementation-handoff
---

# Protobuf Preset API Handoff to UI

## Summary

The preset launcher API is now schema-first. The source of truth is:

```text
proto/claw/presets/v1/presets.proto
```

The backend still speaks JSON over HTTP, but responses are emitted with Go `protojson` and frontend responses should be decoded with `fromJson` from `@bufbuild/protobuf`.

## Generated files

Go:

```text
internal/pb/proto/claw/presets/v1/presets.pb.go
```

TypeScript preset API only:

```text
web/src/pb/proto/claw/presets/v1/presets_pb.ts
```

Important: dashboard WebSocket/entity TypeScript is intentionally **not** generated from protobuf. Keep using the hand-written dashboard JSON types in `web/src/types/dashboard.ts` for WebSocket snapshots/events/entities.

Frontend runtime dependency:

```text
@bufbuild/protobuf
```

## Frontend import examples

```ts
import { fromJson } from '@bufbuild/protobuf';
import {
  PresetListResponseSchema,
  PreviewResultSchema,
  StartPresetRunResponseSchema,
  type PresetListResponse,
  type PreviewResult,
  type StartPresetRunResponse,
} from '@/pb/proto/claw/presets/v1/presets_pb';
```

RTK Query should decode responses at the API boundary:

```ts
transformResponse: (response: unknown) =>
  fromJson(PresetListResponseSchema, response as any)
```

Do not normalize protobuf messages in Redux. Keep generated message shapes in RTK Query cache and derive widget props inside components.

## Architectural split: preset HTTP protobuf vs dashboard WebSocket JSON

The frontend/backend contract intentionally uses two different type strategies:

| Channel | Transport | Type strategy | Why |
| --- | --- | --- | --- |
| Preset HTTP API | JSON emitted by Go `protojson` | Generated protobuf TS + `fromJson` | Request/response API has a stable schema and benefits from shared codegen. |
| Dashboard WebSocket snapshots/events/entities | Plain JSON frames from sessionstream/websocket transport | Hand-written TS interfaces in `web/src/types/dashboard.ts` | WebSocket payloads arrive as plain JSON without protobuf `$typeName`; dashboard proto messages contain `int64` fields that generated TS represents as `bigint`, while current WS JSON uses normal numbers/strings. |

Do **not** migrate these hand-written dashboard entity types to generated protobuf TS as part of preset API work:

- `ClawRunEntity`
- `ClawMessageEntity`
- `ClawToolExecutionEntity`
- `ClawBashExecutionEntity`
- `ClawThinkingEntity`
- `ClawRawFrameEntity`
- WebSocket frame/snapshot wrappers

Attempting to use generated `Message<T>` types for those WebSocket entities creates incompatible expectations (`$typeName`, `bigint` for `int64`) and breaks the current plain-JSON reducer path. This is not a temporary TODO; it is the deliberate split unless the WebSocket transport itself is redesigned to send protobuf-shaped JSON.

`buf.gen.yaml` therefore limits TypeScript generation to `claw.presets.v1.*`. Go generation still includes both dashboard and preset protobufs because the backend sessionstream/dashboard service uses dashboard protobuf messages internally.

## Bringing frontend and backend together

The integration goal is:

```text
ScenarioLauncher selection
  -> preview endpoint
  -> start endpoint
  -> returned sessionId/runId selected in dashboard
  -> existing sessionstream WebSocket shows live progress
```

Current backend status:

- The backend exposes all preset endpoints under `/api/dashboard/presets`.
- All three catalog presets are materializable and startable.
- `/start` creates generated DB files and then launches through `dashboard.SubmitStartRun`.
- Live progress uses the existing dashboard/sessionstream WebSocket path.
- The response invariant is `sessionId == runId == sessionstream.SessionId`.

Current frontend status:

- `web/src/services/dashboardApi.ts` already has preset RTK Query endpoints.
- Preset responses are decoded with generated protobuf schemas using `fromJson`.
- `web/src/types/presets.ts` keeps small UI helpers around generated protobuf types.
- `web/src/services/msw/presetFixtures.ts` and `presetHandlers.ts` are protobuf-shaped and Storybook-build validated.

### Recommended integration sequence

1. **Run backend and frontend together**

   ```bash
   devctl up --force --timeout 900s
   ```

   Or run backend only plus a separate frontend:

   ```bash
   devctl up --profile backend --force --timeout 900s
   cd web && pnpm dev --host 127.0.0.1 --port 5173
   ```

2. **Confirm Vite proxy reaches backend**

   In the browser app or terminal:

   ```bash
   curl -s http://127.0.0.1:5173/api/dashboard/presets | jq '.presets[].id'
   ```

   Expected ids:

   ```text
   inventory-reorder-v1
   invoice-audit-v1
   support-triage-v1
   ```

3. **Use RTK Query preset hooks in the launcher**

   The app-level flow should use:

   ```ts
   const { data: presetList, isLoading } = useGetPresetsQuery();
   const [previewPreset] = usePreviewPresetMutation();
   const [startPresetRun] = useStartPresetRunMutation();
   ```

   Pass `presetList?.presets ?? []` into `ScenarioLauncher`.

4. **Preview with plain form-state parameters**

   UI form state should remain a plain object:

   ```ts
   Record<string, unknown>
   ```

   Send it as protojson-compatible JSON:

   ```ts
   await previewPreset({
     presetId,
     body: { parameters },
   }).unwrap();
   ```

   RTK Query decodes the response with `fromJson(PreviewResultSchema, ...)`.

5. **Render preview errors and summaries**

   Preview validation failures return HTTP `400` but still have `PreviewResult` shape:

   ```text
   valid: false
   fieldErrors: [{ field, code, message }]
   inputSummary/outputSummary present when available
   ```

   The UI should map `fieldErrors` by `field` and show them next to matching `ParameterField` controls.

6. **Start the preset run**

   Start with the same parameter object:

   ```ts
   const result = await startPresetRun({
     presetId,
     body: {
       parameters,
       piMode: 'rpc',
       noDocker: false,
     },
   }).unwrap();
   ```

   Optional request fields:

   - `runId`
   - `agentImage`
   - `piMode`
   - `noDocker`
   - `piHomePath`
   - `piHomeReadOnly`

7. **Select the returned run/session**

   After start succeeds:

   ```ts
   wsManager.selectRun(result.runId, dispatch);
   ```

   Use `result.sessionId` and `result.runId` interchangeably for subscription identity; they are intentionally equal.

8. **Show generated artifact paths**

   `result.preset` contains:

   - `inputDbPath`
   - `outputDbPath`
   - `presetJsonPath`
   - `promptPath`

   Show these in a compact debug/details panel so designers and operators can verify the generated run directory.

9. **Rely on the existing WebSocket for live progress**

   Do not poll preset endpoints after start. The live timeline comes from:

   ```text
   GET /api/dashboard/ws
   ```

   The returned `runId` should become the active dashboard run, and the existing WebSocket manager/reducer should process sessionstream events.

10. **Switch Storybook/MSW to backend only when needed**

   Storybook should continue using MSW for design work. For backend integration testing, use the Vite app with the backend profile instead of trying to make Storybook hit the live backend.

### Integration acceptance checklist

- [ ] `GET /api/dashboard/presets` from the Vite app returns the three preset ids.
- [ ] Scenario cards render from generated protobuf `PresetSummary` values.
- [ ] Selecting Invoice Audit populates parameter defaults.
- [ ] Preview returns `PreviewResult.valid === true` and displays input/output summaries.
- [ ] Empty required `task` displays a field-level validation error.
- [ ] Start returns `accepted === true`, `status === "starting"`, and `sessionId === runId`.
- [ ] Generated artifact paths are visible in the UI or debug pane.
- [ ] The returned run becomes selected in the dashboard.
- [ ] WebSocket/sessionstream updates appear in the existing timeline/run list.
- [ ] Duplicate `runId` conflicts are displayed as a user-visible error.

### Known integration caveats

- Generic non-preview errors may still be legacy `{ "error": "..." }` JSON rather than protobuf `PresetApiError`. The UI should handle both a top-level `error` string and protobuf `fieldErrors`.
- `google.protobuf.Struct` parameters decode as plain JS objects; keep form state plain and avoid trying to store generated `Struct` messages in component state.
- Generated protobuf enum values are numeric after `fromJson`; use UI helpers such as `parameterTypeName` and `difficultyLabel` instead of comparing strings directly.
- Do not reintroduce hand-written 1:1 API mirror interfaces for preset responses.

## Endpoints

Base path:

```text
/api/dashboard
```

### List presets

```http
GET /api/dashboard/presets
```

Response type:

```text
claw.presets.v1.PresetListResponse
```

Example response:

```json
{
  "schemaVersion": 1,
  "presets": [
    {
      "schemaVersion": 1,
      "id": "invoice-audit-v1",
      "version": "1.0.0",
      "title": "Invoice Audit",
      "summary": "Find overdue invoices, prioritize high-value accounts, and draft next collection actions.",
      "category": "finance",
      "difficulty": "DIFFICULTY_MEDIUM",
      "estimatedRows": 250,
      "parameters": [
        {
          "name": "task",
          "label": "Task",
          "type": "PARAMETER_TYPE_TEXTAREA",
          "required": true,
          "defaultValue": "Find overdue invoices above $500 and draft next actions for account managers.",
          "help": "Describe what the agent should do with the invoice/customer data.",
          "placeholder": "Find overdue invoices above $500..."
        }
      ],
      "outputTables": ["findings", "recommended_actions", "email_drafts", "agent_notes"],
      "tags": ["finance", "collections", "sqlite"]
    }
  ]
}
```

### Preset detail

```http
GET /api/dashboard/presets/{presetId}
```

Response type:

```text
claw.presets.v1.PresetDetailResponse
```

Use this if the UI needs full input/output schemas and prompt-template context. The current launcher can mostly work from `PresetSummary`.

### Preview preset

```http
POST /api/dashboard/presets/{presetId}/preview
Content-Type: application/json
```

Request type:

```text
claw.presets.v1.PreviewRequest
```

Example request:

```json
{
  "parameters": {
    "task": "Find overdue invoices above $750.",
    "minimum_amount_cents": 75000,
    "tone": "professional",
    "include_email_drafts": true
  }
}
```

Response type:

```text
claw.presets.v1.PreviewResult
```

Example success response:

```json
{
  "schemaVersion": 1,
  "presetId": "invoice-audit-v1",
  "presetVersion": "1.0.0",
  "valid": true,
  "renderedPrompt": "You are working with /data/input.db and /data/output.db...",
  "inputSummary": {
    "tables": [
      { "name": "customers", "rows": 25 },
      { "name": "invoices", "rows": 120 }
    ]
  },
  "outputSummary": {
    "tables": [
      { "name": "findings" },
      { "name": "recommended_actions" },
      { "name": "email_drafts" },
      { "name": "agent_notes" }
    ]
  }
}
```

Example validation response (`400`):

```json
{
  "schemaVersion": 1,
  "presetId": "invoice-audit-v1",
  "presetVersion": "1.0.0",
  "valid": false,
  "fieldErrors": [
    { "field": "task", "code": "required", "message": "Task is required" }
  ],
  "inputSummary": { "tables": [ { "name": "customers", "rows": 25 } ] },
  "outputSummary": { "tables": [ { "name": "findings" } ] }
}
```

### Start preset run

```http
POST /api/dashboard/presets/{presetId}/start
Content-Type: application/json
```

Request type:

```text
claw.presets.v1.StartPresetRunRequest
```

Example request:

```json
{
  "runId": "invoice-demo-001",
  "parameters": {
    "task": "Find overdue invoices above $750.",
    "minimum_amount_cents": 75000
  },
  "piMode": "rpc",
  "noDocker": false
}
```

Response type:

```text
claw.presets.v1.StartPresetRunResponse
```

Example response:

```json
{
  "schemaVersion": 1,
  "sessionId": "invoice-demo-001",
  "runId": "invoice-demo-001",
  "accepted": true,
  "status": "starting",
  "preset": {
    "schemaVersion": 1,
    "id": "invoice-audit-v1",
    "version": "1.0.0",
    "inputDbPath": ".claw-runs/devctl/preset-runs/invoice-demo-001/input.db",
    "outputDbPath": ".claw-runs/devctl/preset-runs/invoice-demo-001/output.db",
    "presetJsonPath": ".claw-runs/devctl/preset-runs/invoice-demo-001/preset.json",
    "promptPath": ".claw-runs/devctl/preset-runs/invoice-demo-001/prompt.md"
  }
}
```

Important invariant:

```text
sessionId == runId == sessionstream.SessionId
```

After start, subscribe/select this run in the existing dashboard WebSocket flow. Real progress is delivered by sessionstream, not by polling the preset endpoint.

## Error responses

Known mappings:

| Case | HTTP | Shape |
| --- | ---: | --- |
| Missing preset | 404 | `{ "error": "..." }` currently |
| Preview validation | 400 | `PreviewResult` with `valid:false` and `fieldErrors` |
| Start validation | 400 | `PresetApiError` if parameter validation reaches generic mapper |
| Duplicate run id/materialized directory | 409 | `{ "error": "..." }` currently |
| Dashboard service missing | 503 | `{ "error": "dashboard service not initialized" }` |

Generic errors are not fully protobuf-shaped yet. The UI should handle both `fieldErrors` and a top-level `error` string.

## Scenarios currently materializable

- `invoice-audit-v1`
- `support-triage-v1`
- `inventory-reorder-v1`

All three appear in `GET /api/dashboard/presets` and can be started. Support and inventory have smaller deterministic seed datasets than Invoice Audit, but they create real input/output DBs and run through the same sessionstream start path.

## Generated DB layout

```text
.claw-runs/.../preset-runs/{runId}/
  input.db
  output.db
  preset.json
  prompt.md
  session.jsonl
```

The output DB includes:

- Claw run-log tables: `metadata`, `runs`, `events`, `messages`, `rpc_events`
- preset provenance tables: `preset_metadata`, `preset_parameters`, `preset_files`, `preset_runs`
- scenario output tables, e.g. Invoice Audit `findings`, `recommended_actions`, `email_drafts`, `agent_notes`

## MSW guidance

MSW fixtures should return protojson lowerCamel JSON. The current fixture file is:

```text
web/src/services/msw/presetFixtures.ts
```

It uses generated schemas and `fromJson` to keep fixture messages aligned with protobuf types. Hand-written TypeScript API mirrors should not be reintroduced.

## Validation commands

Backend/API:

```bash
buf lint
buf generate
go test ./...
```

Frontend:

```bash
cd web
pnpm typecheck
pnpm build
pnpm build-storybook
```
