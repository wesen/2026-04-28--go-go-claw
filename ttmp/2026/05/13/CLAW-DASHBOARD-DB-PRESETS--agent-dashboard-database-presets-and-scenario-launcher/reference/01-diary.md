---
Title: Diary
Ticket: CLAW-DASHBOARD-DB-PRESETS
Status: active
Topics:
    - dashboard
    - sqlite
    - presets
    - frontend
    - agents
    - scenarios
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: internal/api/dashboard.go
      Note: Current dashboard start-run endpoint that preset start should reuse or wrap
    - Path: internal/runtime/runtime.go
      Note: Runtime input/output DB path handling and prompt defaults
    - Path: internal/store/store.go
      Note: Current output DB run-log schema and input validation
    - Path: web/src/components/molecules/StartRunForm/StartRunForm.tsx
      Note: Current raw DB path launcher that should evolve into advanced mode
    - Path: web/src/services/dashboardApi.ts
      Note: Current RTK Query dashboard API slice to extend with preset endpoints
ExternalSources: []
Summary: Chronological diary for the database presets and scenario launcher ticket.
LastUpdated: 2026-05-13T08:25:18.455125972-04:00
WhatFor: Record design and implementation decisions for CLAW-DASHBOARD-DB-PRESETS.
WhenToUse: Read before resuming implementation or reviewing the preset launcher design.
---

# Diary

## Goal

Capture the design and eventual implementation journey for adding database presets and scenario-based run launching to the Claw streaming dashboard.

## Step 1: Ticket Creation and Preset Launcher Design

This step created the new ticket and produced the first full design package for making agent runs easier to start from the dashboard. The design shifts the user experience from “manually provide input/output DB paths” to “choose a scenario, fill task parameters, generate DBs, and start a streaming run.”

The resulting document proposes a backend `internal/presets` package, preset catalog APIs, SQLite materialization, frontend scenario launcher components, and a scenario catalog with schema sketches and ASCII UI mockups.

### Prompt Context

**User prompt (verbatim):** "Create a new ticket where I want the agent dashboard to make it easy to actually create the input and output dbs, by providing presets.

The output dbs should mostly have a preexisting schema, while th einput db should be a combo of prepopulated schema and data, and a way to add parameters (say, a task) in the web form.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.

Keep a diary as you work.

Propose a whole set of potential "scenarios", and sketch out both schemas (doesn't need to be full sql, just fields and stuff) as well as ASCII screenshots of ptoential task starting UIs."

**Assistant interpretation:** Create a new docmgr ticket and write a long-form intern-facing design for preset-driven SQLite input/output DB generation and scenario launch UI, including scenario ideas, schema sketches, API design, implementation phases, and UI mockups, then upload it to reMarkable.

**Inferred user intent:** Make the dashboard usable for realistic demonstrations and evaluations by eliminating manual DB setup, while documenting the design clearly enough for a new implementer to build it safely.

### What I did

- Created docmgr ticket `CLAW-DASHBOARD-DB-PRESETS`.
- Created design document `design/01-database-presets-and-scenario-launcher-design.md`.
- Created diary document `reference/01-diary.md`.
- Read current relevant files:
  - `internal/api/dashboard.go`,
  - `internal/runtime/runtime.go`,
  - `internal/store/store.go`,
  - `proto/claw/dashboard/v1/dashboard.proto`,
  - existing frontend handoff doc for `CLAW-STREAMING-DASHBOARD`.
- Wrote a design that covers:
  - current dashboard run-launch flow,
  - preset-driven architecture,
  - backend package layout,
  - API contracts,
  - Go type sketches,
  - SQLite materialization strategy,
  - frontend components and RTK Query endpoints,
  - scenario catalog,
  - input/output schema sketches,
  - ASCII UI mockups,
  - implementation phases,
  - testing strategy,
  - risks and mitigations.
- Replaced the default task file with a phased implementation checklist.
- Uploaded the design+diary bundle to reMarkable as `CLAW_DB_Presets_Scenario_Launcher_Design.pdf` under `/ai/2026/05/13/CLAW-DASHBOARD-DB-PRESETS`.

### Why

The current dashboard proves streaming run visibility, but real use still requires manually preparing SQLite input and output databases. Presets make the dashboard demoable, testable, and repeatable: each scenario can create known input data, define the output contract, collect task parameters, and start a run through the existing sessionstream-backed dashboard.

### What worked

- The existing backend already has a clean low-level start-run API that accepts input/output DB paths and prompt, so the preset launcher can wrap that instead of rewriting runtime execution.
- `internal/runtime/runtime.go` already initializes the output DB with run-log schema, giving a natural place to add scenario-specific output tables.
- The frontend already has `StartRunForm`, RTK Query, MSW, Storybook, and macos1 theming, so the scenario launcher can be implemented as a focused UI evolution rather than a new app.
- `remarquee upload bundle` succeeded and uploaded the design package to reMarkable.

### What didn't work

- N/A for this design step. No code was implemented beyond ticket/document files.

### What I learned

- The critical design question is where scenario-specific output tables live. The recommendation is to put them in the same output DB as the run-log schema, with provenance tables to distinguish preset metadata from runtime tables.
- The first implementation should ship one complete scenario (`invoice-audit-v1`) instead of trying to implement the entire scenario catalog at once.

### What was tricky to build

The tricky part was balancing a broad scenario catalog with an implementable first slice. The design proposes many scenarios for product direction, but the implementation phases intentionally start with a minimal catalog and one end-to-end materializer. This avoids creating a large library of untested schema definitions before proving the API/UI workflow.

### What warrants a second pair of eyes

- Whether scenario-specific output tables should live inside the same output DB as `runs/events/messages/rpc_events` or in a separate scenario output DB.
- Whether the first preset start endpoint should be `POST /api/dashboard/presets/{id}/start` or an extension of `POST /api/dashboard/sessions` with `preset_id` and `preset_parameters`.
- Whether the agent is expected to write output DB tables directly, or whether v1 should only collect structured output in messages and import later.

### What should be done in the future

- Implement Phase 1 catalog types and `invoice-audit-v1`.
- Add a dedicated output table viewer after preset starts are working.
- Add dynamic devctl commands for preset smoke tests once APIs exist.

### Code review instructions

- Start with `design/01-database-presets-and-scenario-launcher-design.md` sections 6–9 for architecture and backend APIs.
- Review scenario sketches in section 12 for domain realism and output-table usefulness.
- Cross-reference current start-run code in `internal/api/dashboard.go` and `internal/runtime/runtime.go`.

### Technical details

Upload command:

```bash
remarquee upload bundle \
  ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/01-database-presets-and-scenario-launcher-design.md \
  ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/reference/01-diary.md \
  --name "CLAW DB Presets Scenario Launcher Design" \
  --remote-dir "/ai/2026/05/13/CLAW-DASHBOARD-DB-PRESETS" \
  --toc-depth 2 \
  --non-interactive
```

Upload result:

```text
OK: uploaded CLAW_DB_Presets_Scenario_Launcher_Design.pdf -> /ai/2026/05/13/CLAW-DASHBOARD-DB-PRESETS
```

Primary ticket path:

```text
ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher
```

Primary design doc:

```text
ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/01-database-presets-and-scenario-launcher-design.md
```

## Step 2: Backend/UI Task Split and Parallel UI Ticket

This step converted the preset launcher work into two parallel tracks. The existing `CLAW-DASHBOARD-DB-PRESETS` ticket is now explicitly backend-only, with detailed phases for preset types, catalog, validation, SQLite materialization, HTTP APIs, and start-run integration. A new `CLAW-DASHBOARD-PRESET-UI` ticket now owns the React, Storybook, MSW, and graphic-design work.

The split lets backend implementation and UI exploration proceed at the same time. The backend can stabilize the catalog/materialization/API contract while the designer works from MSW mocks and the getting started guide.

### Prompt Context

**User prompt (verbatim):** "Create a full set of tasks and phases in thsi ticket for the backend work, and a separate new ticket that is fully about the UI, the react, the storybook. Put a getting started document for our graphic designer to find their marks, guidelines for the current react, etc... Then I'll have them working on that in parallel"

**Assistant interpretation:** Rewrite this ticket’s tasks into backend-only phases, create a new UI ticket, and write a designer onboarding document explaining the current React/Storybook/os-core setup and first UI work packages.

**Inferred user intent:** Avoid blocking UI/design work on backend implementation by giving each workstream its own ticket, task list, and documentation.

### What I did

- Rewrote `CLAW-DASHBOARD-DB-PRESETS/tasks.md` as backend-only phases 0–12.
- Added detailed backend task phases for:
  - type model,
  - catalog,
  - parameter validation,
  - prompt preview,
  - SQLite helpers,
  - invoice materializer,
  - output DB/run-log integration,
  - materialization service,
  - preset API routes,
  - start-run integration,
  - additional scenarios,
  - devctl smoke support,
  - backend handoff to UI.
- Created new ticket `CLAW-DASHBOARD-PRESET-UI`.
- Created `CLAW-DASHBOARD-PRESET-UI/design/01-graphic-designer-getting-started-guide.md`.
- Created `CLAW-DASHBOARD-PRESET-UI/reference/01-diary.md`.
- Created UI-only task phases for React, Storybook, MSW, scenario launcher components, macos1 polish, and backend integration.

### Why

The original design ticket mixed backend and frontend phases. That was acceptable for product design, but not for parallel execution. Backend work needs Go/SQLite/API sequencing; UI work needs Storybook mocks and visual iteration. Splitting the tickets makes ownership and review boundaries clear.

### What worked

- The backend task list now has phase-sized commits and concrete validation commands.
- The UI ticket can begin immediately using MSW fixtures without waiting for preset API implementation.
- The designer guide points directly to the current React files and theme conventions.

### What didn't work

- N/A. This was planning/documentation work.

### What I learned

- The preset launcher is naturally a contract-first feature: backend defines catalog and parameter schema; UI can mock that contract early and replace it later.
- The current macos1 Storybook setup is mature enough to be the designer’s primary workspace.

### What was tricky to build

The tricky part was avoiding duplicate ownership. The UI ticket includes mocked backend contracts for design, but the actual backend routes and materializer remain owned by `CLAW-DASHBOARD-DB-PRESETS`. The handoff point is explicit: update MSW fixtures once backend JSON responses are final.

### What warrants a second pair of eyes

- Whether the backend task phases are too granular or just right for intern execution.
- Whether the UI ticket should include a separate Vite-only profile beyond Storybook and fullstack.
- Whether output inspection UI should be part of this first UI ticket or a follow-up after backend result-table endpoints exist.

### What should be done in the future

- Backend implementer starts Phase 1 in `internal/presets`.
- Designer starts UI Phase 1 with MSW fixtures and static Storybook stories.
- Backend and UI coordinate on the final preset API response shapes before Phase 7 UI integration.

### Code review instructions

- Review `CLAW-DASHBOARD-DB-PRESETS/tasks.md` for backend sequencing.
- Review `CLAW-DASHBOARD-PRESET-UI/design/01-graphic-designer-getting-started-guide.md` for frontend accuracy.
- Review `CLAW-DASHBOARD-PRESET-UI/tasks.md` for clear UI-only scope.

### Technical details

New UI ticket path:

```text
ttmp/2026/05/13/CLAW-DASHBOARD-PRESET-UI--agent-dashboard-preset-launcher-ui
```
