---
Title: Diary
Ticket: CLAW-DASHBOARD-PRESET-UI
Status: active
Topics:
    - dashboard
    - frontend
    - react
    - storybook
    - os-core
    - presets
    - scenarios
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: web/src/App.tsx
      Note: Main themed dashboard app wrapper
    - Path: web/.storybook/preview.tsx
      Note: Storybook MSW and macos1 theme setup
    - Path: web/src/components/organisms/DashboardShell/DashboardShell.tsx
      Note: Integration point for scenario launcher
    - Path: web/src/components/molecules/StartRunForm/StartRunForm.tsx
      Note: Existing raw-path form to preserve as advanced mode
    - Path: web/src/services/msw/fixtures.ts
      Note: Shared fixtures to extend with preset scenarios
ExternalSources: []
Summary: Diary for the preset launcher UI ticket.
LastUpdated: 2026-05-13T00:00:00Z
WhatFor: Record UI design and implementation progress for the scenario/preset launcher.
WhenToUse: Read before resuming UI work or reviewing designer changes.
---

# Diary

## Goal

Track the React/Storybook/os-core UI work for the database preset scenario launcher, separate from backend preset API/materialization implementation.

## Step 1: UI Ticket Creation and Designer Getting Started Guide

This step split the preset launcher UI work into its own ticket so a graphic designer/frontend implementer can work in parallel with backend preset API development. The ticket now has a scoped task plan and a getting started guide explaining how to run Storybook, where the current React components live, what the macos1 theme rules are, and which components to build first.

The guide intentionally starts from the designer’s workflow: use Storybook with MSW mocks, establish visual marks, build scenario cards and parameter fields, then integrate with the real backend contract once it lands.

### Prompt Context

**User prompt (verbatim):** "Create a full set of tasks and phases in thsi ticket for the backend work, and a separate new ticket that is fully about the UI, the react, the storybook. Put a getting started document for our graphic designer to find their marks, guidelines for the current react, etc... Then I'll have them working on that in parallel"

**Assistant interpretation:** Expand the existing preset DB ticket into backend-only phases, create a separate UI ticket for React/Storybook/design work, and write a designer-focused onboarding guide.

**Inferred user intent:** Enable backend and UI work to proceed in parallel without task ownership confusion, and give the designer enough repo-specific context to start productively.

### What I did

- Created ticket `CLAW-DASHBOARD-PRESET-UI`.
- Created `design/01-graphic-designer-getting-started-guide.md`.
- Created `reference/01-diary.md`.
- Wrote a UI-only phased task plan in `tasks.md`.
- Documented current React architecture:
  - `App.tsx`,
  - `DashboardShell`,
  - `StartRunForm`,
  - Storybook preview,
  - MSW fixtures/handlers,
  - RTK Query service,
  - macos1 bridge CSS.
- Documented visual rules for os-core/macOS1 theme tokens.
- Documented proposed UI components:
  - `ScenarioCard`,
  - `ParameterField`,
  - `PresetPreview`,
  - `ScenarioLauncher`.
- Documented mocked backend contract for list/preview/start preset endpoints so UI work can begin before backend APIs land.

### Why

The backend work involves Go packages, SQLite materialization, and HTTP contracts. The UI work involves form design, Storybook, macos1 visual polish, MSW fixtures, and React component composition. Keeping them in one task list would create coordination noise and make it harder for the designer to know where to start.

### What worked

- The existing frontend structure already has clear atoms/molecules/organisms directories and co-located stories.
- Storybook already has MSW and macos1 theme setup, so the designer can work without a backend server.
- The backend design doc already includes schema sketches and ASCII UI mockups, which can seed the designer’s first visual explorations.

### What didn't work

- N/A. This was a documentation/planning step.

### What I learned

- The UI ticket should not wait for backend implementation. Mocked presets are enough to design the launcher and all its states.
- The most important designer guardrail is theme consistency: use `var(--hc-*)` tokens, square corners, and Storybook screenshots.

### What was tricky to build

The tricky part was drawing the boundary between tickets. The UI ticket still needs to know the intended backend JSON contract, but it should not own backend API implementation. The guide includes a mocked contract and explicitly says to update fixtures once the backend contract lands.

### What warrants a second pair of eyes

- Whether the proposed component split (`ScenarioCard`, `ParameterField`, `PresetPreview`, `ScenarioLauncher`) is the right granularity for the designer.
- Whether the first UI work package should be static stories only or include RTK Query/MSW hooks immediately.

### What should be done in the future

- Designer should run Storybook and add first static `ScenarioLauncher` stories.
- Backend should implement Phase 1/2 in `CLAW-DASHBOARD-DB-PRESETS`.
- Once backend APIs stabilize, update UI MSW fixtures to match real responses exactly.

### Code review instructions

- Review `design/01-graphic-designer-getting-started-guide.md` for accuracy against current frontend files.
- Review `tasks.md` to ensure all UI work is scoped away from backend materialization.
- Validate Storybook instructions manually if needed.

### Technical details

Ticket path:

```text
ttmp/2026/05/13/CLAW-DASHBOARD-PRESET-UI--agent-dashboard-preset-launcher-ui
```

## Step 2: Phase 1 — Preset Types, MSW Fixtures, ScenarioCard, ParameterField, PresetPreview, ScenarioLauncher

This step implemented the complete Phase 1 component library for the preset launcher UI. All four new components were built with co-located CSS, stories, and barrel exports. MSW fixtures provide realistic mock data for three presets (invoice audit, support triage, inventory reorder), and MSW handlers serve list/preview/start endpoints. TypeScript types cover the full preset API contract.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Begin implementing the UI components for the preset launcher ticket, running Storybook for visual validation and committing at natural boundaries.

**Inferred user intent:** Make concrete progress on the UI ticket by building the component library, verifying it visually in Storybook, and committing working code.

**Commit (code):** 8876a20 — "feat(web): add preset types, MSW fixtures/handlers, ScenarioCard, ParameterField, PresetPreview, ScenarioLauncher"

### What I did

- Created `web/src/types/presets.ts` with full TypeScript types: `PresetSummary`, `ParameterSpec`, `PresetPreviewResponse`, `PresetStartResponse`, plus `buildInitialValues()` helper
- Exported all preset types from `web/src/types/index.ts`
- Created `web/src/services/msw/presetFixtures.ts` with 3 presets (invoice-audit-v1, support-triage-v1, inventory-reorder-v1) plus preview/start/invalid/warning response fixtures
- Created `web/src/services/msw/presetHandlers.ts` with MSW handlers for preset CRUD endpoints
- Built `ScenarioCard` molecule with selected/disabled/hover states and stories
- Built `ParameterField` molecule supporting textarea, number, boolean, select, string types with validation error state
- Built `PresetPreview` organism showing input/output tables, prompt length, warnings, collapsible full prompt
- Built `ScenarioLauncher` organism composing catalog + form + preview + start flow
- Registered all components in barrel exports

### Why

These are the core building blocks needed before integrating into the DashboardShell. Each component is independently testable in Storybook with MSW mocks.

### What worked

- `tsc --noEmit` passed clean after every component addition
- Storybook rendered all stories without errors
- MSW handlers with simulated delay feel realistic
- The macos1 theme tokens apply correctly

### What didn't work

- Text wrapping issue wasn't caught until integrated into the narrow 260px sidebar.

### What I learned

- The os-core `[data-part="btn"]` styles include `white-space: nowrap`, which prevents text wrapping. Must override with `white-space: normal`.

### What was tricky to build

Diagnosed text wrapping via `window.getComputedStyle()` finding `white-space: nowrap` inherited from os-core button theme.

### What warrants a second pair of eyes

- DashboardShell manages significant local state. Could extract to custom hook if it grows.
- ScenarioLauncher (standalone) and DashboardShell preset form have overlapping logic.

### What should be done in the future

- Extract shared preset form logic into a `usePresetLauncher` custom hook.
- Add mobile viewport stories.
- Add advanced paths disclosure.

### Code review instructions

- Review `web/src/types/presets.ts` for the type contract
- Check `web/src/services/msw/presetFixtures.ts` for realistic mock data
- Review each component's `.tsx` + `.stories.tsx`
- Run `cd web && npx tsc --noEmit` and Storybook

## Step 3: Phase 2+5 — RTK Query Preset Hooks, DashboardShell Integration, Visual Fixes

This step extended the RTK Query API with preset endpoints, integrated the preset launcher into DashboardShell with a split layout (catalog in sidebar, form in main area), and fixed ScenarioCard text wrapping and contrast issues discovered during visual testing.

### Prompt Context

**User prompt (verbatim):** (see Step 2)

**Assistant interpretation:** Continue implementing by adding RTK Query hooks, integrating into the real DashboardShell, and fixing visual issues found in Storybook.

**Inferred user intent:** Connect the UI components to real data plumbing and verify the full dashboard layout works.

**Commit (code):** 1369345 — "feat(web): integrate ScenarioLauncher into DashboardShell, add RTK Query preset hooks"

### What I did

- Extended `dashboardApi.ts` with 4 new endpoints: `getPresets`, `getPreset`, `previewPreset`, `startPresetRun`
- Added `Preset` to `tagTypes` for cache invalidation
- Exported new RTK Query hooks
- Rewrote `DashboardShell` to manage preset state directly
- Split layout: scenario cards in sidebar (grouped by category), parameter form + preview in main content area
- Updated `App.tsx` to wire RTK Query hooks and auto-select new runs via WS on preset start
- Updated all DashboardShell stories with new preset-related props
- Fixed ScenarioCard: overrode os-core `white-space: nowrap` with `white-space: normal`
- Fixed ScenarioCard: changed selected hover from grey-on-grey to `#222`/`#fff`
- Added DashboardShell CSS for preset categories, preset form, and actions

### Why

The standalone ScenarioLauncher works for isolated stories, but the real dashboard needs the catalog in the narrow sidebar with the form taking the wide main area. Managing state in DashboardShell keeps it local while RTK Query handles server data.

### What worked

- The split layout immediately looked correct
- Preview shows input/output summaries and enables Start button
- `tsc --noEmit` passes clean
- All existing stories still render correctly

### What didn't work

- Storybook crashed twice during rapid HMR cycles, requiring manual restarts
- The `data-part="btn"` os-core styles had to be overridden explicitly

### What I learned

- When using os-core themed `<button data-part="btn">`, always check computed styles for inherited constraints
- `window.getComputedStyle(el)` is the fastest way to diagnose text wrapping issues
- Storybook HMR can crash during rapid file changes

### What was tricky to build

The text wrapping bug was subtle. I added `overflow-wrap: break-word` and `overflow: hidden` but neither helped because the real culprit was `white-space: nowrap` inherited from the os-core button theme. Only after `getComputedStyle` did I see `whiteSpace: "nowrap"`. Fix was `white-space: normal`.

### What warrants a second pair of eyes

- `App.tsx` calls `wsManager.selectRun()` on preset start — verify this correctly subscribes to the new run's WS events
- The DashboardShell preset form doesn't have "advanced paths" yet

### What should be done in the future

- Add advanced paths disclosure to the DashboardShell preset form
- Extract shared `usePresetLauncher` hook
- Add mobile viewport stories
- Update MSW fixtures to match real backend responses

### Code review instructions

- Review `web/src/services/dashboardApi.ts` for the 4 new endpoints
- Review `web/src/App.tsx` for RTK Query wiring and WS integration
- Review `web/src/components/organisms/DashboardShell/DashboardShell.tsx` for split layout
- Run Storybook, navigate to DashboardShell/WithScenarioLauncher, click Invoice Audit → Preview

### Technical details

Commit: `1369345`
