# Tasks

## Scope

This ticket is **UI-only** for the database preset/scenario launcher: React components, Storybook stories, MSW mocks, RTK Query integration, macos1 visual design, and frontend UX polish.

Backend preset catalog/materialization/API implementation is tracked in `CLAW-DASHBOARD-DB-PRESETS`. The UI should use MSW fixtures first, then switch to the real backend endpoints as they land.

## Phase 0 — Designer onboarding and visual marks

- [x] Create UI ticket workspace.
- [x] Create graphic designer getting started guide.
- [x] Create UI diary.
- [x] Link current frontend files and backend design docs.
- [ ] Designer reads the getting started guide and runs Storybook.
- [ ] Designer captures 2–3 baseline screenshots of current DashboardShell and StartRunForm.
- [ ] Designer records first visual observations in the ticket diary or review notes.

## Phase 1 — Storybook/MSW preset fixtures

- [ ] Add preset TypeScript shapes in `web/src/types/presets.ts` using mocked backend contract.
- [ ] Add fixture presets to `web/src/services/msw/fixtures.ts`:
  - [ ] invoice audit,
  - [ ] support triage,
  - [ ] inventory reorder,
  - [ ] one empty/error state fixture.
- [ ] Add MSW handlers for:
  - [ ] `GET /api/dashboard/presets`,
  - [ ] `GET /api/dashboard/presets/:presetId`,
  - [ ] `POST /api/dashboard/presets/:presetId/preview`,
  - [ ] `POST /api/dashboard/presets/:presetId/start`.
- [ ] Add stories proving the mocked API states work.
- [ ] Validate: `cd web && npx tsc --noEmit`.
- [ ] Commit Phase 1.

## Phase 2 — Preset API hooks

- [ ] Extend `web/src/services/dashboardApi.ts` or add `web/src/services/presetApi.ts`.
- [ ] Add RTK Query hooks:
  - [ ] `useGetPresetsQuery`,
  - [ ] `useGetPresetQuery`,
  - [ ] `usePreviewPresetMutation`,
  - [ ] `useStartPresetRunMutation`.
- [ ] Add loading/error response types.
- [ ] Add Storybook examples that use MSW-backed hooks where practical.
- [ ] Validate: `cd web && npx tsc --noEmit`.
- [ ] Commit Phase 2.

## Phase 3 — Molecules for preset launcher

- [ ] Add `ScenarioCard` molecule directory with `.tsx`, `.css`, `.stories.tsx`, `index.ts`.
- [ ] Add `ParameterField` molecule directory with `.tsx`, `.css`, `.stories.tsx`, `index.ts`.
- [ ] Add `OutputContractTable` or `SchemaSummary` molecule if needed.
- [ ] Add stories for:
  - [ ] selected/unselected scenario card,
  - [ ] disabled/coming-soon scenario card,
  - [ ] textarea parameter,
  - [ ] number parameter,
  - [ ] boolean parameter,
  - [ ] select parameter,
  - [ ] validation error state.
- [ ] Use os-core/macOS1 tokens only; no hardcoded dark-theme colors.
- [ ] Validate: `cd web && npx tsc --noEmit` and Storybook renders.
- [ ] Commit Phase 3.

## Phase 4 — Organisms for scenario launch

- [ ] Add `PresetPreview` organism with prompt/schema/path preview.
- [ ] Add `ScenarioLauncher` organism with catalog, selected preset, parameter form, preview, and start action.
- [ ] Add `AdvancedRunPaths` or advanced disclosure for raw `input_db_path` / `output_db_path` mode.
- [ ] Add Storybook stories for:
  - [ ] Invoice Audit happy path,
  - [ ] loading catalog,
  - [ ] empty catalog,
  - [ ] invalid parameters,
  - [ ] preview success,
  - [ ] preview error,
  - [ ] start-run loading,
  - [ ] start-run error,
  - [ ] mobile viewport.
- [ ] Validate: `cd web && npx tsc --noEmit` and Storybook renders.
- [ ] Commit Phase 4.

## Phase 5 — DashboardShell integration

- [ ] Replace default `StartRunForm` usage in `DashboardShell` with `ScenarioLauncher`.
- [ ] Keep `StartRunForm` available as an advanced/raw mode or compatibility story.
- [ ] On successful preset start, select the returned run id and subscribe through `wsManager`.
- [ ] Preserve existing run list and timeline behavior.
- [ ] Add Storybook stories showing DashboardShell with scenario launcher.
- [ ] Validate: Storybook DashboardShell desktop and mobile screenshots.
- [ ] Commit Phase 5.

## Phase 6 — Visual design polish

- [ ] Define spacing, density, and hierarchy rules for scenario cards and parameter forms.
- [ ] Ensure all controls use macos1 theme tokens and square corners.
- [ ] Add visual states for:
  - [ ] focused fields,
  - [ ] validation errors,
  - [ ] active selected preset,
  - [ ] disabled/coming-soon preset,
  - [ ] preview stale vs current,
  - [ ] run start pending.
- [ ] Verify mobile layout at ~390x844.
- [ ] Use VLM screenshot review for before/after comparisons.
- [ ] Commit Phase 6.

## Phase 7 — Backend integration pass

- [ ] Replace mocked endpoint assumptions with final backend JSON contract from `CLAW-DASHBOARD-DB-PRESETS`.
- [ ] Update MSW fixtures to match real responses exactly.
- [ ] Run against `devctl up --profile fullstack`.
- [ ] Verify:
  - [ ] preset list loads from backend,
  - [ ] preview renders from backend,
  - [ ] start creates a real run,
  - [ ] timeline subscribes to the new run,
  - [ ] raw advanced mode still works.
- [ ] Commit Phase 7.

## Phase 8 — Final designer handoff and docs

- [ ] Add final screenshots to ticket `sources/` or `various/` if useful.
- [ ] Update getting started guide with final component names and runbook.
- [ ] Add a short designer review checklist.
- [ ] Validate: `cd web && npx tsc --noEmit && pnpm build`.
- [ ] Commit final UI docs.
