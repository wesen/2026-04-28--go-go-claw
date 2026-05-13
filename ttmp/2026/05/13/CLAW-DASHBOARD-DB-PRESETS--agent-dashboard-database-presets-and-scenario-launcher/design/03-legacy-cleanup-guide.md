---
Title: Legacy Cleanup Guide After Preset Protobuf Migration
Ticket: CLAW-DASHBOARD-DB-PRESETS
Status: active
Topics:
  - dashboard
  - presets
  - protobuf
  - cleanup
  - frontend-coordination
DocType: design
Intent: cleanup-plan
---

# Legacy Cleanup Guide After Preset Protobuf Migration

## Goal

This guide records which legacy pieces can be removed after the preset API moved to protobuf-generated Go/TypeScript types and protojson JSON transport.

The key rule is: **backend-internal cleanup is safe when the wire JSON contract stays unchanged; frontend-visible shape/import changes need coordination.**

## Source of truth now

Preset API schema:

```text
proto/claw/presets/v1/presets.proto
```

Generated code:

```text
internal/pb/proto/claw/presets/v1/presets.pb.go
web/src/pb/proto/claw/presets/v1/presets_pb.ts
```

Backend transport:

```text
JSON over HTTP, encoded with protojson lowerCamel names.
```

Frontend consumption:

```text
RTK Query transformResponse -> fromJson(...Schema, response)
```

## Cleanup buckets

## A. Safe backend-only cleanup, no frontend coordination needed

These tasks should not change HTTP response/request JSON shape.

### A1. Remove hand-written Go API DTO structs

Remove from `internal/presets/types.go` if no longer needed:

- `PresetListResponse`
- `PresetDetailResponse`
- `StartPresetRunResponse`
- `MaterializeSummary`
- `MaterializeResult.ToSummary()`

Replace usage with direct protobuf adapter helpers.

Keep domain structs used by business logic:

- `Preset`
- `PresetSummary`
- `ParameterSpec`
- `DBSchema`
- `PreviewRequest`
- `PreviewResult`
- `MaterializeRequest`
- `MaterializeResult`
- `FieldError`

Rationale: domain structs are still useful for validation, catalog logic, prompt rendering, materialization, and SQLite generation. Only API response DTO mirrors are redundant.

### A2. Simplify backend protobuf adapters

Update `internal/presets/proto.go` so adapters build protobuf messages directly from domain structs:

- `PresetSummariesToProto([]PresetSummary)`
- `PresetDetailToProto(Preset)`
- `MaterializeResultToProtoSummary(MaterializeResult)`
- `StartPresetRunResponseToProto(sessionID, runID, status string, accepted bool, result MaterializeResult)`

Avoid converting through removed hand-written DTO wrappers.

### A3. Remove/replace old JSON DTO tests

Remove tests that assert hand-written JSON DTO shape for deleted structs, especially in:

```text
internal/presets/types_test.go
```

Keep or add tests that assert:

- domain helper behavior,
- protobuf adapter behavior,
- API protojson lowerCamel output,
- parameter validation errors.

### A4. Keep wire shape unchanged

While performing A1-A3, endpoint responses must remain generated protobuf JSON:

- list -> `PresetListResponse`
- detail -> `PresetDetailResponse`
- preview -> `PreviewResult`
- start -> `StartPresetRunResponse`

Validate with:

```bash
go test ./internal/presets ./internal/api ./...
```

## B. Frontend-visible cleanup; coordinate with UI team

These tasks can break in-flight frontend work or require import updates.

### B1. Remove frontend compatibility aliases

Current transitional aliases live in:

```text
web/src/types/presets.ts
```

Examples:

- `ListPresetsResponse = PresetListResponse`
- `PresetPreviewResponse = PreviewResult`
- `PresetStartResponse = StartPresetRunResponse`
- `PresetRunInfo = MaterializeSummary`

Eventually replace component imports with generated protobuf names directly, then remove aliases.

Coordinate because designers/frontend implementers may already import aliases.

### B2. Normalize all preset errors to `PresetApiError`

Today preview validation returns protobuf `PreviewResult`, while some generic errors may still return legacy:

```json
{ "error": "..." }
```

A cleaner future contract is:

```text
PresetApiError
```

for all non-preview-error failures. Coordinate because UI error handling changes.

### B3. Rename/remove MSW fixture exports

MSW fixtures are now protobuf-aligned, but exported names may preserve older component expectations. Coordinate before deleting/renaming fixture exports used by Storybook stories.

### B4. Enforce protojson camelCase requests everywhere

Preset endpoints should use:

```json
{ "runId": "...", "noDocker": true, "piMode": "rpc" }
```

not:

```json
{ "run_id": "...", "no_docker": true, "pi_mode": "rpc" }
```

Coordinate if examples or frontend branches still use old snake_case names.

## C. Larger legacy removals; needs explicit product/operator decision

### C1. Embedded fallback HTML/JS dashboard

Legacy code in `internal/api/server.go`:

- `GET /`
- `GET /app.js`
- `indexHTML`
- `appJS`

This predates the React/Vite dashboard. It can likely be replaced by static frontend serving later, but do not remove without confirming no one relies on the tiny fallback UI for smoke/debug.

### C2. Legacy `/v1/runs` polling API

Routes in `internal/api/server.go`:

- `POST /v1/runs`
- `GET /v1/runs`
- `GET /v1/runs/{id}`
- `GET /v1/runs/{id}/events`
- `GET /v1/runs/{id}/messages`
- `GET /v1/runs/{id}/rpc-events`

The sessionstream dashboard path is now primary, but these routes may still be useful for scripts or output DB debugging. Remove only after search/confirmation.

### C3. Dashboard frontend hand-written protocol types are not legacy

Keep the hand-written dashboard WebSocket/entity types in:

```text
web/src/types/dashboard.ts
```

They are not legacy DTO mirrors. They model the actual WebSocket transport, which delivers plain JSON frames/entities without protobuf `$typeName` metadata. The generated protobuf TypeScript representation for dashboard messages would also use `bigint` for `int64` fields, while the current WebSocket JSON path uses plain JSON values.

Do not migrate dashboard WebSocket entities to generated protobuf TS unless the WebSocket transport is redesigned to emit protobuf-shaped JSON or binary protobuf. Preset HTTP endpoints can use generated protobuf types; dashboard WebSocket entities should remain hand-written JSON types.

## Recommended order

1. Do A1-A4 now: backend-only DTO/adapter/test cleanup.
2. Coordinate B1-B4 with UI team before removing aliases/error shapes.
3. Decide C1/C2 with product/operator context.
4. Treat C3 as a separate frontend architecture cleanup.

## Validation checklist

Backend cleanup:

```bash
go test ./internal/presets ./internal/api ./...
go test ./...
```

Full contract confidence:

```bash
buf lint
buf generate
go test ./...
cd web && pnpm typecheck
```

If frontend files change:

```bash
cd web && pnpm build
cd web && pnpm build-storybook
```
