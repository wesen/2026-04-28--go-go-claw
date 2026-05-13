# Tasks

## Phase 0 — Ticket/design baseline

- [x] Create ticket workspace.
- [x] Create design document.
- [x] Create diary document.
- [x] Relate relevant existing backend/frontend files.
- [x] Upload design bundle to reMarkable.

## Phase 1 — Preset catalog foundation

- [ ] Add `internal/presets/types.go` with `Preset`, `ParameterSpec`, `DBSchema`, `TableSpec`, and materialization result types.
- [ ] Add `internal/presets/catalog.go` with `ListPresets`, `GetPreset`, and ID uniqueness validation.
- [ ] Add first scenario definition: `invoice-audit-v1`.
- [ ] Add tests for catalog uniqueness, required fields, and default parameter validation.

## Phase 2 — SQLite materializer

- [ ] Add `internal/presets/materializer.go` to create per-run input/output DBs under `.claw-runs/preset-runs/{runID}/`.
- [ ] Add SQLite helper functions for safe table creation and seed insertion.
- [ ] Add provenance tables (`preset_metadata`, `preset_parameters`, `preset_runs`).
- [ ] Ensure output DB contains existing claw run-log schema plus scenario output tables.
- [ ] Add materializer tests that inspect generated DB files and table existence.

## Phase 3 — Dashboard preset APIs

- [ ] Add `internal/api/dashboard_presets.go`.
- [ ] Mount `GET /api/dashboard/presets`.
- [ ] Mount `GET /api/dashboard/presets/{presetId}`.
- [ ] Mount `POST /api/dashboard/presets/{presetId}/preview`.
- [ ] Mount `POST /api/dashboard/presets/{presetId}/start`.
- [ ] Reuse existing `dashboard.Service.SubmitStartRun` after materialization.
- [ ] Add HTTP tests for list/detail/preview/start and invalid parameter handling.

## Phase 4 — Frontend API, MSW, and types

- [ ] Add `web/src/types/presets.ts`.
- [ ] Extend `web/src/services/dashboardApi.ts` or add `web/src/services/presetApi.ts`.
- [ ] Add MSW fixtures and handlers for preset list/detail/preview/start.
- [ ] Add Storybook stories for preset API states.

## Phase 5 — Scenario launcher UI

- [ ] Add `ScenarioCard` molecule.
- [ ] Add `ParameterField` molecule.
- [ ] Add `PresetPreview` organism.
- [ ] Add `ScenarioLauncher` organism.
- [ ] Replace default `StartRunForm` in `DashboardShell` with scenario launcher.
- [ ] Preserve raw input/output DB path fields behind an Advanced disclosure.
- [ ] On successful start, select the new run and subscribe to that run session.
- [ ] Add Storybook stories for Invoice Audit, invalid params, loading, and error states.

## Phase 6 — Additional scenarios

- [ ] Add `support-triage-v1`.
- [ ] Add `inventory-reorder-v1`.
- [ ] Add at least one security/data-quality scenario if time permits.
- [ ] Add seed data edge cases for each scenario.

## Phase 7 — Output inspection follow-up

- [ ] Add optional output table list endpoint.
- [ ] Add optional output table read endpoint.
- [ ] Add UI tab for output tables next to timeline.
- [ ] Add download/export helpers if useful.
