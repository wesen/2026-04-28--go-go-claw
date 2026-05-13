# Tasks

## Scope

This ticket is **backend-only** for database presets and scenario materialization. UI/React/Storybook work is tracked separately in `CLAW-DASHBOARD-PRESET-UI` so backend and design/frontend work can proceed in parallel.

The backend contract should make the UI ticket easy: expose a preset catalog, parameter schemas, preview output, and start-run endpoint that materializes input/output SQLite DBs before calling the existing dashboard runtime start path.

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

## Phase 10 — Additional backend scenarios

- [ ] Add `support-triage-v1` with input/output schemas and deterministic seed data.
- [ ] Add `inventory-reorder-v1` with input/output schemas and deterministic seed data.
- [ ] Add at least one more scenario if time permits:
  - [ ] `security-alert-v1`, or
  - [ ] `data-quality-v1`.
- [ ] Add tests for each scenario's seed data and schema.
- [ ] Ensure `GET /api/dashboard/presets` returns all complete scenarios.
- [ ] Validate: `go test ./internal/presets ./internal/api ./...`.
- [ ] Commit Phase 10.

## Phase 11 — Operational/devctl smoke support

- [ ] Add devctl dynamic command or documented runbook for preset list/preview/start smoke tests.
- [ ] Add backend-only curl examples to `DEVCTL.md` or ticket playbook.
- [ ] Verify with `devctl up --profile backend --force` and curl commands if feasible.
- [ ] Document generated DB file layout and cleanup policy.
- [ ] Validate: `go test ./...`.
- [ ] Commit Phase 11.

## Phase 12 — Backend handoff to UI ticket

- [ ] Write or update a backend API handoff document for `CLAW-DASHBOARD-PRESET-UI`.
- [ ] Include final JSON examples for list/detail/preview/start.
- [ ] Include error response examples.
- [ ] Include MSW fixture suggestions.
- [ ] Mark backend contract ready for UI implementation.
- [ ] Commit docs.
