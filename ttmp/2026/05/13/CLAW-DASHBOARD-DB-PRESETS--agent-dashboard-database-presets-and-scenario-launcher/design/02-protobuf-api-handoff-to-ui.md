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

TypeScript:

```text
web/src/pb/proto/claw/presets/v1/presets_pb.ts
```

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
