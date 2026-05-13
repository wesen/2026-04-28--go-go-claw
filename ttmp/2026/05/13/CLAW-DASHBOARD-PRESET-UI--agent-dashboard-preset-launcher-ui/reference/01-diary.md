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
