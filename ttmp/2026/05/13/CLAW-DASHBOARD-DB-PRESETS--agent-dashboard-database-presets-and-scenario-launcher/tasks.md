# Tasks

## Scope

This ticket is **backend-first** for database presets and scenario materialization. UI/React/Storybook components are tracked separately in `CLAW-DASHBOARD-PRESET-UI`, but protobuf contract/code generation is intentionally tracked here because it defines the shared Go/TypeScript API boundary.

The backend contract should make the UI ticket easy: expose a preset catalog, parameter schemas, preview output, and start-run endpoint that materializes input/output SQLite DBs before calling the existing dashboard runtime start path. The next contract iteration should use protobuf-generated Go and TypeScript types for exchanged payloads, with JSON transport via `protojson`/`fromJson`.

## Phase 0 — Ticket/design baseline

- [x] Create ticket workspace.
- [x] Create design document.
- [x] Create diary document.
- [x] Relate relevant existing backend/frontend files.
- [x] Upload design bundle to reMarkable.
- [x] Split backend work from UI work and create a separate UI ticket.

## Phase 1 — Backend package skeleton and type model

- [x] Add `internal/presets/types.go`.
- [x] Define `Preset` with id, version, title, summary, category, difficulty, parameter specs, input schema, output schema, and prompt template.
- [x] Define `ParameterSpec` with type, label, required/default/help/options/min/max/pattern metadata.
- [x] Define `DBSchema`, `TableSpec`, `ColumnSpec`, `IndexSpec`, `ViewSpec`.
- [x] Define `MaterializeRequest`, `MaterializeResult`, `PreviewRequest`, `PreviewResult`.
- [x] Define stable JSON response DTOs for API exposure; do not expose Go-only internals directly if fields need frontend-friendly names.
- [x] Add package-level errors such as `ErrPresetNotFound`, `ErrInvalidParameters`, `ErrUnsafePath`.
- [x] Add initial tests for JSON marshaling of public DTOs.
- [x] Validate: `go test ./internal/presets ./...`.
- [x] Commit Phase 1.

## Phase 2 — Preset catalog and parameter validation

- [x] Add `internal/presets/catalog.go`.
- [x] Implement `Catalog` with `List()`, `Get(id)`, and `MustRegister(...)` or static constructor.
- [x] Ensure preset IDs are unique and stable.
- [x] Implement default parameter expansion.
- [x] Implement parameter validation for:
  - [x] required string/textarea values,
  - [x] number min/max,
  - [x] boolean defaults,
  - [x] select/multiselect allowed values,
  - [x] date string format,
  - [x] unknown parameter rejection or warning policy.
- [x] Add normalized parameter output with deterministic ordering where needed for tests/provenance.
- [x] Add `invoice-audit-v1` preset metadata without materialization logic yet.
- [x] Add `support-triage-v1` and `inventory-reorder-v1` as catalog entries if they can be defined without seed generation; otherwise leave them out until Phase 6.
- [x] Tests:
  - [x] list returns stable sorted presets,
  - [x] get missing preset returns a typed error,
  - [x] duplicate ID detection fails,
  - [x] defaults validate,
  - [x] invalid params return field-level errors.
- [x] Validate: `go test ./internal/presets ./...`.
- [x] Commit Phase 2.

## Phase 3 — Prompt rendering and preview support

- [x] Add prompt rendering helper for preset templates.
- [x] Decide template engine: minimal `text/template` is preferred for v1.
- [x] Add safe rendering context containing preset metadata, normalized parameters, input schema summary, and output schema summary.
- [x] Implement `Preview(ctx, presetID, params)` that validates params and returns:
  - [x] rendered prompt,
  - [x] input table summaries,
  - [x] output table summaries,
  - [x] warnings,
  - [x] estimated generated paths or path pattern.
- [x] Ensure previews have no filesystem side effects.
- [x] Add tests for invoice prompt rendering and preview response stability.
- [x] Validate: `go test ./internal/presets ./...`.
- [x] Commit Phase 3.

## Phase 4 — SQLite schema application helpers

- [x] Add `internal/presets/sqlite.go`.
- [x] Implement safe SQLite open/create helper for generated DB files.
- [x] Implement table creation from `DBSchema` without accepting raw user SQL.
- [x] Implement helper to inspect tables/columns for tests.
- [x] Implement seed insertion helpers from typed seed rows.
- [x] Implement provenance tables:
  - [x] `preset_metadata`,
  - [x] `preset_parameters`,
  - [x] `preset_files`.
- [x] Implement path guard: generated paths must remain under configured runs directory.
- [x] Add tests for path traversal rejection.
- [x] Add tests for schema application and seed insertion.
- [x] Validate: `go test ./internal/presets ./...`.
- [x] Commit Phase 4.

## Phase 5 — Invoice Audit materializer

- [x] Add `internal/presets/scenarios/invoice_audit.go` or equivalent file.
- [x] Define input schema tables:
  - [x] `customers`,
  - [x] `contacts`,
  - [x] `invoices`,
  - [x] `payments`,
  - [x] `notes`.
- [x] Define output schema tables:
  - [x] `findings`,
  - [x] `recommended_actions`,
  - [x] `email_drafts`,
  - [x] `agent_notes`.
- [x] Add deterministic seed data with edge cases:
  - [x] paid invoices,
  - [x] overdue invoices above threshold,
  - [x] overdue invoices below threshold,
  - [x] disputed invoices,
  - [x] missing primary contact,
  - [x] high-risk customer notes.
- [x] Implement seed generation influenced by parameters where useful.
- [x] Add tests checking row counts and representative edge-case rows.
- [x] Validate: `go test ./internal/presets ./...`.
- [x] Commit Phase 5.

## Phase 6 — Output DB initialization and run-log schema integration

- [x] Decide implementation method for applying existing `store.Init` schema to generated output DB.
- [x] Prefer using `store.Open(outputPath)` + `Init(ctx)` for the run-log schema, then reopen/apply scenario output schema if needed.
- [x] Ensure generated output DB includes:
  - [x] existing `metadata`, `runs`, `events`, `messages`, `rpc_events`,
  - [x] preset provenance tables,
  - [x] scenario output tables.
- [x] Add `preset_runs` table to output DB.
- [x] Write one row to `preset_runs` before run start with run id, preset id/version, parameter JSON, DB paths, and rendered prompt.
- [x] Add integration test that opens generated output DB and checks both run-log and scenario tables exist.
- [x] Validate: `go test ./internal/presets ./internal/store ./...`.
- [x] Commit Phase 6.

## Phase 7 — Materialization service

- [x] Add `Materializer` type with configured runs directory and clock/id generator hooks for tests.
- [x] Implement `Materialize(ctx, MaterializeRequest)`.
- [x] Generate run ID when missing using preset id + timestamp/uuid-safe suffix.
- [x] Create directory layout:
  - [x] `.claw-runs/preset-runs/{runID}/input.db`,
  - [x] `.claw-runs/preset-runs/{runID}/output.db`,
  - [x] `.claw-runs/preset-runs/{runID}/preset.json`,
  - [x] `.claw-runs/preset-runs/{runID}/prompt.md`.
- [x] Return paths and rendered prompt to caller.
- [x] Ensure repeated materialization with the same run id fails clearly unless an explicit overwrite flag is added later.
- [x] Add tests for deterministic run ID injection, file creation, prompt file creation, and no-overwrite behavior.
- [x] Validate: `go test ./internal/presets ./...`.
- [x] Commit Phase 7.

## Phase 8 — Dashboard preset API routes

- [x] Add `internal/api/dashboard_presets.go`.
- [x] Add API server option or dependency wiring for preset catalog/materializer if needed.
- [x] Mount `GET /api/dashboard/presets`.
- [x] Mount `GET /api/dashboard/presets/{presetId}`.
- [x] Mount `POST /api/dashboard/presets/{presetId}/preview`.
- [x] Mount `POST /api/dashboard/presets/{presetId}/start`.
- [x] Define request/response structs:
  - [x] `presetListResponse`,
  - [x] `presetDetailResponse`,
  - [x] `presetPreviewRequest/Response`,
  - [x] `startPresetRunRequest/Response`.
- [x] Map validation errors to `400` with field-level details.
- [x] Map missing preset to `404`.
- [x] Map materialization failures to `500` unless caused by invalid params/path.
- [x] Add API tests for all routes.
- [x] Validate: `go test ./internal/api ./internal/presets ./...`.
- [x] Commit Phase 8.

## Phase 9 — Start-run integration

- [x] In `POST /api/dashboard/presets/{presetId}/start`, call materializer first.
- [x] Build `dashboardv1.StartRunCommand` using materialized `InputDBPath`, `OutputDBPath`, and rendered prompt.
- [x] Preserve `run_id == sessionstream.SessionId` invariant.
- [x] Support request options:
  - [x] `run_id`,
  - [x] `pi_mode`,
  - [x] `no_docker`,
  - [x] `agent_image`,
  - [x] optional `pi_home_path`/`pi_home_read_only` if needed.
- [x] Return existing dashboard session response plus preset materialization metadata.
- [x] Add integration test proving preset start creates DB files and returns `202` accepted.
- [ ] Add WebSocket smoke test if feasible: subscribe to returned run id and verify snapshot frames.
- [x] Validate: `go test ./internal/api ./internal/dashboard ./internal/presets ./...`.
- [x] Commit Phase 9.

## Phase 10 — Protobuf contract design for preset API

- [x] Add `proto/claw/presets/v1/presets.proto`.
- [x] Use package `claw.presets.v1` and Go package `github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/presets/v1;presetv1`.
- [x] Add `schema_version` to all top-level response messages and any long-lived artifact messages.
- [x] Define enum messages:
  - [x] `ParameterType` (`STRING`, `TEXTAREA`, `NUMBER`, `BOOLEAN`, `SELECT`, `MULTI_SELECT`, `DATE`),
  - [x] `Difficulty` (`EASY`, `MEDIUM`, `HARD`).
- [x] Define catalog/schema messages:
  - [x] `ParameterOption`,
  - [x] `ParameterSpec`,
  - [x] `ColumnSpec`,
  - [x] `TableSpec`,
  - [x] `IndexSpec`,
  - [x] `ViewSpec`,
  - [x] `DbSchema`,
  - [x] `TableSummary`,
  - [x] `SchemaSummary`,
  - [x] `Preset`,
  - [x] `PresetSummary`.
- [x] Use `google.protobuf.Value` for `ParameterSpec.default_value`.
- [x] Use `google.protobuf.Struct` for request `parameters` maps and materialized normalized parameters.
- [x] Prefer `int32`/`uint32` for counts/schema versions where possible to avoid unnecessary JS `bigint` handling.
- [x] Use `int64` only where values really need it; document that TS receives `bigint` from `fromJson`.
- [x] Define API messages:
  - [x] `PresetListResponse`,
  - [x] `PresetDetailResponse`,
  - [x] `PreviewRequest`,
  - [x] `PreviewResult`,
  - [x] `FieldError`,
  - [x] `MaterializeSummary`,
  - [x] `StartPresetRunRequest`,
  - [x] `StartPresetRunResponse`,
  - [x] `PresetApiError` if needed for structured non-preview errors.
- [x] Decide request field naming in proto only; rely on protojson lowerCamel JSON and stop hand-authoring mixed snake/camel DTOs.
- [x] Add comments in the proto for unsupported/incomplete presets and `/start` semantics.
- [x] Validate with `buf lint` once Buf configuration is updated in Phase 11.
- [x] Commit Phase 10.

## Phase 11 — Buf v2 Go + TypeScript code generation setup

- [x] Upgrade `buf.yaml` and `buf.gen.yaml` to Buf v2 syntax.
- [x] Keep existing dashboard proto generation working for `proto/claw/dashboard/v1/dashboard.proto`.
- [x] Generate Go protobuf code into `internal/pb` with source-relative paths.
- [x] Generate TypeScript protobuf code for `claw.presets.v1.*` only into `web/src/pb` with `protoc-gen-es`/Buf remote plugin:
  - [x] `remote: buf.build/bufbuild/es`,
  - [x] `target=ts`,
  - [x] `import_extension=none`.
- [x] Add `@bufbuild/protobuf` v2 runtime dependency to `web/package.json`.
- [ ] Add or update generation commands:
  - [x] root command: `buf generate`,
  - [ ] optional `go generate ./...` hook if repo convention supports it,
  - [ ] optional package scripts for frontend type validation.
- [x] Run `buf generate` and commit generated Go + TS files.
- [x] Validate:
  - [x] `buf lint`,
  - [x] `buf generate`,
  - [x] `go test ./...`,
  - [x] `cd web && pnpm install --lockfile-only` if dependency lock changes,
  - [x] `cd web && pnpm typecheck`.
- [x] Document that dashboard WebSocket/entity TypeScript remains hand-written plain JSON types and is intentionally excluded from TS protobuf generation.
- [x] Commit Phase 11.

## Phase 12 — Go protobuf adapter layer

- [x] Add `internal/presets/proto.go` or `internal/presets/adapter_proto.go`.
- [x] Implement domain → protobuf conversions:
  - [x] `Preset` → `presetv1.Preset`,
  - [x] `PresetSummary` → `presetv1.PresetSummary`,
  - [x] `DBSchema`/`TableSpec`/`ColumnSpec`/`IndexSpec`/`ViewSpec`,
  - [x] `PreviewResult`,
  - [x] `MaterializeResult`/`MaterializeSummary`,
  - [x] `FieldError`.
- [x] Implement protobuf request → domain conversions:
  - [x] `presetv1.PreviewRequest` → `presets.PreviewRequest`,
  - [x] `presetv1.StartPresetRunRequest` → `presets.StartPresetRunRequest` / `MaterializeRequest`,
  - [x] `google.protobuf.Struct` parameters → `map[string]any` accepted by existing validation.
- [x] Implement normalized parameter conversion back to `google.protobuf.Struct`.
- [x] Add helper functions for `google.protobuf.Value` defaults.
- [x] Add tests for conversion edge cases:
  - [x] string/textarea defaults,
  - [x] numeric defaults and JS-safe representation,
  - [x] booleans,
  - [x] select/multiselect arrays,
  - [x] date strings,
  - [x] field errors.
- [x] Validate: `go test ./internal/presets ./...`.
- [x] Commit Phase 12.

## Phase 13 — REST API migration to protojson payloads

- [x] Update `internal/api/dashboard_presets.go` to encode responses with `protojson.MarshalOptions{UseProtoNames:false, EmitUnpopulated:false}`.
- [x] Decode preview/start request bodies into generated protobuf request messages with `protojson.UnmarshalOptions{DiscardUnknown:false}`.
- [x] Replace hand-written REST response DTO usage with generated protobuf messages:
  - [x] `GET /api/dashboard/presets` → `presetv1.PresetListResponse`,
  - [x] `GET /api/dashboard/presets/{presetId}` → `presetv1.PresetDetailResponse`,
  - [x] `POST /api/dashboard/presets/{presetId}/preview` → `presetv1.PreviewResult`,
  - [x] `POST /api/dashboard/presets/{presetId}/start` → `presetv1.StartPresetRunResponse`.
- [x] Keep JSON transport and `Content-Type: application/json`; do not require binary protobuf over HTTP.
- [x] Map validation errors to protobuf-shaped `PreviewResult.field_errors` / JSON `fieldErrors`.
- [x] Map generic errors to `PresetApiError` JSON if the proto includes it; otherwise keep the existing `{"error": ...}` temporarily and document the exception.
- [x] Update API tests to compare protojson/camelCase response shapes.
- [ ] Add a golden JSON test for at least:
  - [x] list response,
  - [x] preview validation error,
  - [x] start response.
- [x] Validate: `go test ./internal/api ./internal/presets ./...`.
- [x] Commit Phase 13.

## Phase 14 — Frontend RTK Query migration to generated protobuf types

- [x] Replace hand-written preset API mirror interfaces in `web/src/types/presets.ts` with generated imports from `web/src/pb/proto/claw/presets/v1/presets_pb`.
- [x] Keep only UI-specific view-model/prop types that differ from wire messages.
- [x] Update `web/src/services/dashboardApi.ts` preset endpoints to use `fromJson` in `transformResponse`:
  - [x] `PresetListResponseSchema`,
  - [x] `PresetDetailResponseSchema`,
  - [x] `PreviewResultSchema`,
  - [x] `StartPresetRunResponseSchema`.
- [x] Ensure request bodies use generated protobuf message JSON via `toJson` or plain camelCase objects accepted by protojson.
- [x] Do not normalize protobuf messages in Redux slices; keep generated message shapes in RTK Query cache and transform at widget boundaries.
- [x] Update `ScenarioLauncher`, `ScenarioCard`, `ParameterField`, and `PresetPreview` imports/usages as needed.
- [x] Handle `google.protobuf.Struct` parameter maps as plain JSON objects in UI form state.
- [x] Audit any `bigint` fields before rendering or `JSON.stringify`; avoid `int64` in proto where not needed.
- [x] Validate:
  - [x] `cd web && pnpm typecheck`,
  - [x] `cd web && pnpm build`.
- [x] Commit Phase 14.

## Phase 15 — MSW/Storybook protobuf fixture alignment

- [x] Update MSW preset fixtures to match protojson lowerCamel JSON exactly.
- [x] Add generated-type fixture builders where helpful instead of raw untyped objects.
- [ ] Update Storybook stories for:
  - [ ] preset list success/loading/empty,
  - [ ] detail selection,
  - [ ] preview success,
  - [ ] preview validation errors,
  - [ ] start success with `sessionId == runId`,
  - [ ] duplicate materialization/start conflict.
- [x] Ensure Storybook still works with `@bufbuild/protobuf` and generated imports.
- [x] Validate:
  - [x] `cd web && pnpm typecheck`,
  - [x] `cd web && pnpm build-storybook` if feasible.
- [x] Commit Phase 15.

## Phase 16 — End-to-end protobuf contract validation and cleanup

- [ ] Add a small Go test or script that emits protojson for representative preset responses.
- [ ] Add a TS/Vitest test that decodes the same JSON with `fromJson` and validates:
  - [ ] `schemaVersion` round-trips,
  - [ ] `Struct` parameters are plain objects,
  - [ ] repeated fields are arrays,
  - [ ] field errors decode correctly.
- [ ] Remove obsolete hand-written DTOs that duplicate generated protobuf response/request types.
- [ ] Remove stale MSW/TypeScript interfaces that are 1:1 API mirrors.
- [ ] Update ticket design/handoff docs to state that protobuf schema is the source of truth.
- [ ] Update API examples to show protojson lowerCamel JSON.
- [ ] Validate full stack:
  - [ ] `buf lint`,
  - [ ] `buf generate`,
  - [ ] `go test ./...`,
  - [ ] `cd web && pnpm typecheck`,
  - [ ] `cd web && pnpm build`.
- [ ] Commit Phase 16.

## Phase 17 — Additional backend scenarios

- [x] Add `support-triage-v1` with input/output schemas and deterministic seed data.
- [x] Add `inventory-reorder-v1` with input/output schemas and deterministic seed data.
- [ ] Add at least one more scenario if time permits:
  - [ ] `security-alert-v1`, or
  - [ ] `data-quality-v1`.
- [x] Add tests for each scenario's seed data and schema.
- [x] Ensure `GET /api/dashboard/presets` returns all complete scenarios.
- [x] Validate: `go test ./internal/presets ./internal/api ./...`.
- [x] Commit Phase 17.

## Phase 18 — Operational/devctl smoke support

- [x] Add devctl dynamic command or documented runbook for preset list/preview/start smoke tests.
- [x] Add backend-only curl examples to `DEVCTL.md` or ticket playbook.
- [ ] Verify with `devctl up --profile backend --force` and curl commands if feasible.
- [x] Document generated DB file layout and cleanup policy.
- [x] Validate: `go test ./...`.
- [x] Commit Phase 18.

## Phase 19 — Backend handoff to UI ticket

- [x] Write or update a backend API handoff document for `CLAW-DASHBOARD-PRESET-UI`.
- [x] Include final protojson examples for list/detail/preview/start.
- [x] Include error response examples.
- [x] Include generated TypeScript import examples and MSW fixture suggestions.
- [x] Mark backend contract ready for UI implementation.
- [x] Commit docs.
