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
    - Path: .gitignore
      Note: Storybook build artifact ignore rule
    - Path: DEVCTL.md
      Note: Phase 18 operational preset smoke workflow
    - Path: buf.gen.yaml
      Note: |-
        Existing Buf generation config noted for Phase 11
        Phase 11 Go/TS codegen config (commit edd3cb6)
        Preset-only TypeScript protobuf generation
    - Path: buf.yaml
      Note: Existing Buf config noted for Phase 11
    - Path: internal/api/dashboard.go
      Note: Current dashboard start-run endpoint that preset start should reuse or wrap
    - Path: internal/api/dashboard_presets.go
      Note: |-
        Phase 8 preset API routes (commit 1c519d9)
        Phase 9 starts preset runs through dashboard/sessionstream (commit 1aaf804)
        Phase 13 protojson API (commit e10d746)
    - Path: internal/dashboard/commands.go
      Note: Existing SubmitStartRun/sessionstream command path used by Phase 9
    - Path: internal/presets/catalog.go
      Note: Phase 2 catalog helpers (commit e3fcf07)
    - Path: internal/presets/invoice_audit.go
      Note: Phase 5 Invoice Audit seed materializer (commit a86fe2c)
    - Path: internal/presets/materializer.go
      Note: Phase 7 materializer (commit cd69263)
    - Path: internal/presets/output.go
      Note: Phase 6 output DB initialization (commit e8aadd5)
    - Path: internal/presets/preview.go
      Note: Phase 3 prompt preview implementation (commit 5f1a810)
    - Path: internal/presets/preview_test.go
      Note: Phase 3 preview tests (commit 5f1a810)
    - Path: internal/presets/proto.go
      Note: |-
        Phase 12 adapter layer (commit f1a8518)
        Direct protobuf adapter cleanup (commit c7c3230)
    - Path: internal/presets/scenarios.go
      Note: Phase 2 scenario metadata (commit e3fcf07)
    - Path: internal/presets/sqlite.go
      Note: Phase 4 SQLite generation helpers (commit 43d270e)
    - Path: internal/presets/sqlite_test.go
      Note: Phase 4 SQLite helper tests (commit 43d270e)
    - Path: internal/presets/support_inventory.go
      Note: Phase 17 additional scenario materializers
    - Path: internal/presets/types.go
      Note: |-
        Phase 1 type model (commit 5960609)
        Backend-only DTO cleanup (commit c7c3230)
    - Path: internal/presets/types_test.go
      Note: Phase 1 JSON shape tests (commit 5960609)
    - Path: internal/presets/validation.go
      Note: Phase 2 parameter validation (commit e3fcf07)
    - Path: internal/runtime/runtime.go
      Note: Runtime input/output DB path handling and prompt defaults
    - Path: internal/store/store.go
      Note: Current output DB run-log schema and input validation
    - Path: proto/claw/presets/v1/presets.proto
      Note: Phase 10 protobuf schema (commit edd3cb6)
    - Path: ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/02-protobuf-api-handoff-to-ui.md
      Note: Phase 19 UI handoff document
    - Path: ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/03-legacy-cleanup-guide.md
      Note: Legacy cleanup coordination guide
    - Path: ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/tasks.md
      Note: Detailed protobuf migration phases added
    - Path: web/src/components/molecules/StartRunForm/StartRunForm.tsx
      Note: Current raw DB path launcher that should evolve into advanced mode
    - Path: web/src/services/dashboardApi.ts
      Note: |-
        Current RTK Query dashboard API slice to extend with preset endpoints
        Phase 14 frontend fromJson wiring (commit 32ca938)
    - Path: web/src/types/dashboard.ts
      Note: Hand-written dashboard WebSocket entity types intentionally retained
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

## Step 3: Phase 1 Backend Preset Type Model

This step started backend implementation by adding the `internal/presets` package and defining the core type model that the rest of the preset system will build on. The package now has explicit Go structs for presets, parameters, schema descriptions, preview/materialization requests, API response DTOs, and typed errors.

The goal was to create a stable, frontend-friendly contract before adding catalog logic, validation, or SQLite generation. This lets the backend API and UI work converge around predictable JSON names such as `presetId`, `inputDbPath`, `outputTables`, and `fieldErrors`.

### Prompt Context

**User prompt (verbatim):** "Ok, goa head, commit at appropriate intervals, and keep a detailed diary as you work"

**Assistant interpretation:** Begin implementing the backend task plan phase by phase, committing at reasonable boundaries and updating the diary/changelog as work completes.

**Inferred user intent:** Move from planning into backend implementation while preserving reviewability and project memory.

**Commit (code):** 5960609 — "Add preset backend type model"

### What I did

- Created `internal/presets/types.go`.
- Added sentinel errors:
  - `ErrPresetNotFound`,
  - `ErrInvalidParams`,
  - `ErrUnsafePath`,
  - `ErrDuplicatePreset`,
  - `ErrMaterializeExist`.
- Added parameter and difficulty enums.
- Added core preset model:
  - `Preset`,
  - `ParameterSpec`,
  - `ParameterOption`,
  - `DBSchema`,
  - `TableSpec`,
  - `ColumnSpec`,
  - `IndexSpec`,
  - `ViewSpec`.
- Added execution/preview model:
  - `PreviewRequest`,
  - `PreviewResult`,
  - `MaterializeRequest`,
  - `MaterializeResult`,
  - `FieldError`,
  - `ParameterValidationError`.
- Added public API DTOs:
  - `PresetSummary`,
  - `PresetListResponse`,
  - `PresetDetailResponse`,
  - `StartPresetRunRequest`,
  - `StartPresetRunResponse`,
  - `MaterializeSummary`.
- Added helper methods:
  - `Preset.ToSummary()`,
  - `DBSchema.TableNames()`,
  - `DBSchema.Summary()`.
- Added `internal/presets/types_test.go` covering:
  - summary JSON shape,
  - preview JSON shape,
  - materialized start response JSON shape,
  - validation error wrapping,
  - schema summary helpers.
- Marked Phase 1 tasks complete.
- Ran `go test ./internal/presets ./...` successfully.

### Why

The preset launcher depends on a contract that both backend API handlers and frontend/MSW fixtures can share conceptually. Defining this first reduces churn later: catalog, preview, materializer, and API routes all have concrete types to return.

### What worked

- Keeping API DTOs separate from internal helpers makes it easy to preserve frontend-friendly JSON names.
- `ParameterValidationError` wraps `ErrInvalidParams`, which will make later HTTP error mapping straightforward.
- The type-only package compiles without introducing dependencies on runtime, dashboard, store, or API packages.

### What didn't work

- The first test run failed because I named a method `Preset.Summary()` while `Preset` already had a field named `Summary`.

Exact failure:

```text
# github.com/go-go-golems/claw-agent-runtime/internal/presets [github.com/go-go-golems/claw-agent-runtime/internal/presets.test]
internal/presets/types.go:223:17: field and method with the same name Summary
	internal/presets/types.go:40:2: other declaration of Summary
internal/presets/types.go:228:18: cannot use p.Summary (value of type func() PresetSummary) as string value in struct literal
FAIL	github.com/go-go-golems/claw-agent-runtime/internal/presets [build failed]
```

I fixed this by renaming the method to `Preset.ToSummary()`.

### What I learned

- The package should avoid method names that collide with JSON-facing field names. `ToSummary()` is clearer anyway: it signals conversion to a DTO rather than returning the prose summary string.
- Type-only tests are useful because they lock in JSON field naming before frontend code depends on it.

### What was tricky to build

The tricky part was deciding how much to include in Phase 1 without implementing validation or catalog behavior too early. I included shape-only fields and DTOs, but deferred catalog registration, parameter normalization, and materialization. That keeps Phase 1 focused while still allowing later phases to build without redesigning the type layer.

### What warrants a second pair of eyes

- Whether `StartPresetRunRequest` should use snake_case (`run_id`, `pi_mode`) to match the existing dashboard start API or lowerCamelCase to match frontend DTOs. Current design intentionally uses snake_case for incoming command-like request fields and lowerCamelCase for response fields.
- Whether `ParameterSpec.Default any` should remain flexible or become a tagged union / `json.RawMessage` for stricter validation.
- Whether `ViewSpec` should carry raw SQL later or remain documentation-only to avoid accepting arbitrary SQL.

### What should be done in the future

- Phase 2 should implement the catalog, uniqueness checks, default parameter expansion, and validation.
- Phase 2 should add `invoice-audit-v1` metadata using these types.

### Code review instructions

- Start with `internal/presets/types.go` and review JSON tags carefully.
- Then review `internal/presets/types_test.go`; these tests define the API shape expected by later handlers.
- Validate with `go test ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/types.go internal/presets/types_test.go
go test ./internal/presets ./...
```

Note: unrelated frontend/UI files were already present in the working tree while this backend phase was committed. They were intentionally left unstaged and untouched.

## Step 4: Phase 2 Preset Catalog and Parameter Validation

This step made the preset type model useful by adding a catalog, parameter normalization/validation, and the first three scenario metadata definitions. The backend can now list stable preset summaries, look up a preset by id, reject duplicate ids, expand defaults, and return field-level validation errors for malformed user parameters.

The catalog now includes `invoice-audit-v1`, `support-triage-v1`, and `inventory-reorder-v1` as metadata/schema definitions. They do not materialize SQLite seed data yet; that remains for later phases.

### Prompt Context

**User prompt (verbatim):** (see Step 3)

**Assistant interpretation:** Continue backend implementation into Phase 2 after committing Phase 1, while keeping unrelated frontend work untouched.

**Inferred user intent:** Build the backend preset foundation incrementally, validating and committing each phase.

**Commit (code):** e3fcf07 — "Add preset catalog and validation"

### What I did

- Added `internal/presets/catalog.go`:
  - `Catalog`,
  - `NewCatalog`,
  - `MustCatalog`,
  - `DefaultCatalog`,
  - `List`,
  - `Summaries`,
  - `Get`,
  - `IsPresetNotFound`.
- Added `internal/presets/validation.go`:
  - `Preset.Defaults()`,
  - `Preset.ValidateParameters()`,
  - `Preset.NormalizeParameters()`,
  - type validation for string/textarea/date/number/boolean/select/multiselect,
  - min/max checks for numbers,
  - YYYY-MM-DD validation for date parameters,
  - unknown parameter rejection,
  - option validation for select/multiselect.
- Added `internal/presets/scenarios.go`:
  - `InvoiceAuditPreset()`,
  - `SupportTriagePreset()`,
  - `InventoryReorderPreset()`,
  - invoice output schema helper.
- Added `internal/presets/catalog_test.go` covering:
  - stable sorted default catalog list,
  - summaries include output table names,
  - missing preset typed error,
  - duplicate preset id detection,
  - invoice defaults validation,
  - invalid invoice parameter field errors,
  - select/multiselect validation,
  - number validation for JSON floats and numeric strings.
- Marked Phase 2 tasks complete.
- Ran `go test ./internal/presets ./...` successfully.

### Why

The frontend and future API routes need a stable catalog before any DB files are generated. This phase establishes the backend contract for preset metadata and form parameters. The UI can use the same conceptual data shape in MSW fixtures while materialization is built in later phases.

### What worked

- A single `DefaultCatalog()` keeps initial scenario registration simple.
- Parameter validation returns structured `FieldError` values, which should map cleanly to HTTP `400` and frontend field errors later.
- Including Support Triage and Inventory Reorder as metadata now helps the UI ticket design with realistic catalog breadth, without forcing seed-data implementation yet.

### What didn't work

- No test/build failures in this phase.

### What I learned

- Normalizing integral numbers to `int64` makes JSON-float input deterministic for backend tests and later provenance writing.
- Unknown parameter rejection is preferable for v1 because it catches frontend/backend drift quickly.
- Support/Inventory can exist as catalog metadata before seed generation, as long as the materializer later clearly supports only complete materializable presets or implements all registered presets before start endpoints are exposed.

### What was tricky to build

The tricky part was validation strictness. Browser JSON will decode numbers as `float64`, but Go-side defaults may be `int`; users may also pass numeric strings from form controls. The validator accepts those input shapes but normalizes them to either `int64` for whole numbers or `float64` for decimal values.

### What warrants a second pair of eyes

- Whether `SupportTriagePreset` and `InventoryReorderPreset` should be returned from the API before their materializers exist. The API may need a `materializable` or `status` field if we want to show them as coming-soon.
- Whether numeric strings should be accepted or rejected. Accepting them makes HTML form integration easier; rejecting them would make the API stricter.
- Whether default dates such as `2026-05-13` should be fixed for deterministic demos or generated dynamically at preview/materialization time.

### What should be done in the future

- Phase 3 should add prompt rendering and preview responses with no filesystem side effects.
- Phase 4/5 should decide whether all catalog presets are materializable immediately or whether incomplete presets are marked as unavailable.

### Code review instructions

- Review `internal/presets/validation.go` first for parameter semantics and field-error codes.
- Review `internal/presets/scenarios.go` for scenario metadata realism.
- Review `internal/presets/catalog_test.go` for expected catalog behavior.
- Validate with `go test ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/catalog.go internal/presets/validation.go internal/presets/scenarios.go internal/presets/catalog_test.go
go test ./internal/presets ./...
```

## Step 5: Phase 3 Prompt Rendering and Side-Effect-Free Preview

This step added the first behavior that resembles a real backend API response: a catalog preview path that validates parameters, renders a prompt template, and returns input/output table summaries without creating files. This gives the future UI a cheap and safe way to show “what will happen” before a user starts a run.

The implementation uses Go’s standard `text/template` with `missingkey=error`, so prompt templates fail loudly when they reference unavailable data. That keeps scenario definitions honest and avoids silently producing incomplete prompts.

### Prompt Context

**User prompt (verbatim):** (see Step 3)

**Assistant interpretation:** Continue backend implementation into Phase 3 after Phase 2, preserving phase-sized commits and diary entries.

**Inferred user intent:** Build the preset backend in reviewable slices that progressively unlock UI/backend contract work.

**Commit (code):** 5f1a810 — "Add preset prompt preview support"

### What I did

- Added `internal/presets/preview.go`.
- Added `PromptContext` containing:
  - preset metadata,
  - normalized params,
  - input schema summary,
  - output schema summary.
- Added `RenderPrompt(preset, params)` using `text/template` with `missingkey=error`.
- Added `Catalog.Preview(ctx, presetID, req)`.
- Preview now:
  - resolves the preset,
  - validates and normalizes parameters,
  - returns field errors on invalid input,
  - renders the prompt on valid input,
  - returns input/output schema summaries,
  - performs no filesystem side effects.
- Added `internal/presets/preview_test.go` covering:
  - invoice prompt rendering,
  - deterministic side-effect-free preview results,
  - validation errors in preview response,
  - missing preset errors,
  - broken template errors.
- Marked Phase 3 tasks complete.
- Ran `go test ./internal/presets ./...` successfully.

### Why

The frontend scenario launcher needs preview behavior before materialization exists. Preview is also a useful API seam: it proves parameter validation and prompt rendering work without needing SQLite file creation.

### What worked

- Reusing `Preset.ValidateParameters` keeps preview and later materialization behavior aligned.
- `DBSchema.Summary()` gives the UI useful table/row-count information without exposing every schema detail in the summary view.
- The preview tests are deterministic because the response has no timestamps or generated paths.

### What didn't work

- No failures in this phase.

### What I learned

- `text/template` can read map keys via `.Params.task`, which keeps prompt templates readable enough for scenario authors.
- `missingkey=error` is a good guardrail for prompt templates because missing values should be caught in tests, not discovered in live runs.

### What was tricky to build

The tricky part was deciding what preview should return before paths exist. The design mentioned “estimated generated paths or path pattern,” but Phase 3 intentionally omits paths to keep preview side-effect-free and deterministic. Actual paths will be returned by Phase 7 materialization.

### What warrants a second pair of eyes

- Whether preview should include future path patterns now or wait until the materialization service defines exact directory naming.
- Whether broken template errors should be surfaced as `500` API errors or converted into structured scenario configuration errors.
- Whether prompt templates should be allowed to call helper functions later, or remain pure data interpolation for auditability.

### What should be done in the future

- Phase 4 should add SQLite schema helpers that can create input/output DB files from `DBSchema`.
- Phase 5 should use those helpers for Invoice Audit seed data.
- API preview handlers should return validation errors without treating them as server failures.

### Code review instructions

- Start with `internal/presets/preview.go`, especially `Catalog.Preview` error behavior and `RenderPrompt` template options.
- Review `internal/presets/preview_test.go` to confirm invalid previews still return schema summaries and field-level errors.
- Validate with `go test ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/preview.go internal/presets/preview_test.go
go test ./internal/presets ./...
```

## Step 6: Phase 4 SQLite Schema Helpers

This step added the low-level SQLite helpers that later materialization phases will use to create generated input/output databases. The helpers open generated SQLite files safely under a configured runs directory, apply schema definitions from `DBSchema`, insert typed seed rows, inspect tables/columns for tests, and create preset provenance tables.

The important safety property is that schema generation does not accept raw user SQL. Identifiers and column types are validated, identifiers are quoted, and paths must remain under the configured runs directory.

### Prompt Context

**User prompt (verbatim):** (see Step 3)

**Assistant interpretation:** Continue backend implementation into Phase 4, with tests and a focused commit.

**Inferred user intent:** Build the database-generation foundation needed for preset materialization while keeping safety constraints explicit.

**Commit (code):** 43d270e — "Add preset SQLite schema helpers"

### What I did

- Added `internal/presets/sqlite.go`.
- Added safe generated SQLite opening:
  - `OpenGeneratedSQLite(ctx, runsDir, dbPath)`,
  - `EnsureUnderDir(root, target)`.
- Added schema application:
  - `ApplyDBSchema(ctx, db, schema)`,
  - safe table creation from `TableSpec`/`ColumnSpec`,
  - safe index creation from top-level `DBSchema.Indexes`.
- Added provenance schema creation:
  - `preset_metadata`,
  - `preset_parameters`,
  - `preset_files`.
- Added deterministic seed insertion:
  - `SeedRow`,
  - `InsertRows(ctx, db, table, rows)` with sorted columns.
- Added test inspection helpers:
  - `TableInfo`,
  - `InspectTables(ctx, db)`.
- Added validation of SQLite identifiers and allowed column types.
- Added `internal/presets/sqlite_test.go` covering:
  - path traversal rejection,
  - generated DB open/create,
  - schema application,
  - seed row insertion,
  - provenance tables,
  - unsafe identifier rejection,
  - unsafe type rejection,
  - unsafe seed column rejection.
- Marked Phase 4 tasks complete.
- Ran `go test ./internal/presets ./...` successfully.

### Why

The next phases need to create real SQLite databases in predictable run directories. Centralizing this logic avoids duplicating SQL construction in each scenario materializer and gives us one place to enforce path and SQL-safety rules.

### What worked

- Using `DBSchema` as the only schema input makes the helpers reusable for input schemas, output schemas, and provenance tables.
- Sorting seed columns makes insert statements deterministic for tests and easier to reason about.
- The path guard catches both `..` traversal and attempts to use the root directory itself as a generated DB path.

### What didn't work

- The first Phase 4 test/build run failed because I initially referenced fields that the Phase 1 type model does not contain:
  - `TableSpec.Indexes`,
  - `ViewSpec.SQL`,
  - `ColumnSpec.Unique`.

Exact failure:

```text
# github.com/go-go-golems/claw-agent-runtime/internal/presets [github.com/go-go-golems/claw-agent-runtime/internal/presets.test]
internal/presets/sqlite.go:70:31: table.Indexes undefined (type TableSpec has no field or method Indexes)
internal/presets/sqlite.go:77:29: view.SQL undefined (type ViewSpec has no field or method SQL)
internal/presets/sqlite.go:221:12: column.Unique undefined (type ColumnSpec has no field or method Unique)
internal/presets/sqlite_test.go:45:4: unknown field Indexes in struct literal of type TableSpec
FAIL	github.com/go-go-golems/claw-agent-runtime/internal/presets [build failed]
```

I fixed this by using top-level `DBSchema.Indexes`, rejecting all `DBSchema.Views` for generated schemas, and removing column-level unique handling.

### What I learned

- The Phase 1 schema model intentionally kept indexes top-level; Phase 4 should follow that instead of inventing table-local indexes.
- Rejecting views entirely is safer for v1 because the type model has no structured view definition. We can add structured view generation later if needed.

### What was tricky to build

The tricky part was balancing safety with convenience. The helper needs to generate enough SQLite for realistic demo data, but it should not become a raw SQL execution path. The implementation only accepts simple identifiers, a small set of SQLite affinity types, structured references, and structured indexes.

### What warrants a second pair of eyes

- Whether `BOOLEAN` should be emitted as-is or normalized to `INTEGER` for SQLite portability. SQLite accepts arbitrary type names with affinity rules, but explicit `INTEGER` might be clearer.
- Whether rejecting `DBSchema.Views` entirely is too strict or exactly right for v1.
- Whether `EnsureUnderDir` should additionally resolve symlinks with `filepath.EvalSymlinks` once materialization writes real files.

### What should be done in the future

- Phase 5 should use these helpers to create the Invoice Audit input/output DBs and deterministic edge-case seed rows.
- Phase 6 should integrate existing run-log schema creation with generated output DBs.
- Consider adding FK enforcement tests once invoice seed data references real parent rows.

### Code review instructions

- Start with `EnsureUnderDir`, `OpenGeneratedSQLite`, and `ApplyDBSchema` in `internal/presets/sqlite.go`.
- Review `columnDefinition` and `normalizeSQLiteType` for SQL-safety constraints.
- Review `internal/presets/sqlite_test.go` for negative-path coverage.
- Validate with `go test ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/sqlite.go internal/presets/sqlite_test.go
go test ./internal/presets ./...
```

## Step 7: Phase 5 Invoice Audit Seed Materializer

This step turned the Invoice Audit preset from metadata into deterministic input data. The new seed materializer creates realistic customers, contacts, invoices, payments, and notes with explicit edge cases for paid invoices, overdue invoices, below-threshold invoices, disputed invoices, missing primary contacts, and high-risk customer notes.

The seed data is parameter-aware: `minimum_amount_cents` changes the generated above-threshold and below-threshold invoice amounts so previews, prompts, and generated DBs stay conceptually aligned.

### Prompt Context

**User prompt (verbatim):** "do phase 5-8. I'm going for a shower, i wnat you to be done when i come back. Keep a diary (see skill), commit at appropriate intervals."

**Assistant interpretation:** Implement backend preset Phases 5 through 8 quickly but safely, with tests, focused commits, and diary updates.

**Inferred user intent:** Complete the backend preset materialization/API slice while the user is away, preserving review history and validation evidence.

**Commit (code):** a86fe2c — "Add invoice audit seed materializer"

### What I did

- Added `internal/presets/invoice_audit.go`.
- Implemented `MaterializeInvoiceAuditInput(ctx, db, params)`.
- Seeded deterministic rows for:
  - `customers`,
  - `contacts`,
  - `invoices`,
  - `payments`,
  - `notes`.
- Added `internal/presets/invoice_audit_test.go` checking row counts and representative edge cases.
- Marked Phase 5 tasks complete.
- Ran `go test ./internal/presets ./...` successfully.

### Why

Invoice Audit is the first end-to-end scenario. It needs concrete, realistic data before the generic materializer and API can create useful DB files.

### What worked

- The existing `DBSchema` and `InsertRows` helpers were enough to seed the scenario without raw SQL.
- Parameter-influenced invoice amounts made the generated dataset track the user's configured threshold.

### What didn't work

- No build/test failures in this phase.

### What I learned

- Keeping seed rows explicit is easier to review than generating everything algorithmically for v1.
- A small but curated dataset is enough to exercise the agent behavior we want: prioritization, disputes, partial payments, and missing contact handling.

### What was tricky to build

The tricky part was making the seed data deterministic while still reacting to parameters. I kept identities, dates, and row counts fixed, and only adjusted threshold-dependent invoice amounts.

### What warrants a second pair of eyes

- Whether the seed rows are representative enough for a useful demo.
- Whether `minimum_amount_cents` should affect only data, prompt, or both. It currently affects both.

### What should be done in the future

- Add seed materializers for Support Triage and Inventory Reorder in Phase 10.
- Consider adding fixture documentation so designers know what data the agent will see.

### Code review instructions

- Review `internal/presets/invoice_audit.go` for seed realism and parameter behavior.
- Review `internal/presets/invoice_audit_test.go` for edge-case assertions.
- Validate with `go test ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/invoice_audit.go internal/presets/invoice_audit_test.go
go test ./internal/presets ./...
```

## Step 8: Phase 6 Output DB Run-Log Integration

This step initialized generated output databases with both the existing Claw run-log schema and the preset/scenario output schema. The result is one output DB per preset run that can store normal runtime tables plus scenario-specific results and preset provenance.

The implementation uses `store.Open(outputPath).Init(ctx)` for the existing runtime tables, then reopens the same SQLite file through the generated DB helper to add preset provenance, scenario output tables, and the `preset_runs` row.

### Prompt Context

**User prompt (verbatim):** (see Step 7)

**Assistant interpretation:** Continue from Phase 5 into output DB initialization and provenance.

**Inferred user intent:** Make generated output DBs compatible with existing runtime inspection while carrying preset metadata.

**Commit (code):** e8aadd5 — "Initialize preset output databases"

### What I did

- Added/updated `internal/presets/output.go`.
- Added `PresetRunRecord`.
- Added `InitPresetOutputDB(ctx, runsDir, outputPath, preset, record)`.
- Added `ApplyPresetRunSchema(ctx, db)`.
- Added `InsertPresetRun(ctx, db, record)`.
- Ensured output DBs contain:
  - existing `metadata`, `runs`, `events`, `messages`, `rpc_events`,
  - `preset_metadata`, `preset_parameters`, `preset_files`,
  - scenario tables such as `findings`, `recommended_actions`, `email_drafts`, `agent_notes`,
  - `preset_runs`.
- Marked Phase 6 tasks complete.
- Ran `go test ./internal/presets ./internal/store ./...` successfully.

### Why

The dashboard runtime already knows how to write run logs into output DBs. Preset-generated output DBs should not be a parallel format; they should be compatible with the existing store schema and add preset-specific tables alongside it.

### What worked

- Reusing `store.Init` avoided duplicating the legacy run-log schema.
- Reopening the DB after `store.Init` allowed the generic schema helpers to add scenario/provenance tables cleanly.

### What didn't work

- The first output DB integration test failed because `store.Open(outputPath)` does not create parent directories.

Exact failure:

```text
Received unexpected error:
    unable to open database file: out of memory (14)
```

I fixed this by creating `filepath.Dir(outputPath)` before calling `store.Open`.

### What I learned

- `modernc.org/sqlite` can report a missing parent directory as SQLite code 14 with a confusing “out of memory” message.
- Directory creation should live at the output initialization boundary rather than relying on callers.

### What was tricky to build

The tricky part was respecting the existing store abstraction even though its DB handle is private. The solution is a two-step open: initialize through `store.Open(...).Init(ctx)`, close, then reopen through the preset SQLite helper for scenario tables.

### What warrants a second pair of eyes

- Whether `preset_runs` belongs in the output DB only or should also appear in input DB provenance.
- Whether the output DB should receive `preset_parameters` rows immediately, not just `preset_runs.parameters_json`.

### What should be done in the future

- Materializer should call `InitPresetOutputDB` for every generated run.
- Phase 9 should ensure the runtime writes into this same output DB path.

### Code review instructions

- Review `internal/presets/output.go` for schema ordering and error handling.
- Validate with `go test ./internal/presets ./internal/store ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/output.go internal/presets/output_test.go
go test ./internal/presets ./internal/store ./...
```

## Step 9: Phase 7 Materialization Service

This step added the generic materialization service that turns a preset request into a run directory with real SQLite files and artifacts. It now creates `.claw-runs/preset-runs/{runID}/input.db`, `output.db`, `preset.json`, and `prompt.md`.

The materializer also provides deterministic test hooks for time and run IDs, sanitizes run IDs for filesystem use, and rejects repeated materialization unless `Overwrite` is explicitly set.

### Prompt Context

**User prompt (verbatim):** (see Step 7)

**Assistant interpretation:** Build the service layer that ties catalog, validation, prompt rendering, seed DB creation, and output DB initialization together.

**Inferred user intent:** Make preset runs concrete filesystem artifacts that the dashboard API can expose.

**Commit (code):** cd69263 — "Add preset materialization service"

### What I did

- Added `internal/presets/materializer.go`.
- Added `Materializer` with catalog, runs dir, clock, and ID generator hooks.
- Added `NewMaterializer`.
- Implemented `Materialize(ctx, MaterializeRequest)`.
- Generated/sanitized run IDs.
- Created the preset run directory layout.
- Created Invoice Audit `input.db` via `MaterializeInvoiceAuditInput`.
- Created output DB via `InitPresetOutputDB`.
- Wrote `preset.json` and `prompt.md`.
- Added `internal/presets/materializer_test.go` for deterministic IDs, file creation, prompt file contents, no-overwrite behavior, overwrite behavior, and unsupported scenario handling.
- Marked Phase 7 tasks complete.
- Ran `go test ./internal/presets ./...` successfully.

### Why

The API should not know how to create SQLite files or scenario artifacts. A focused materializer keeps preset generation reusable for API routes, CLI/devctl smoke commands, and tests.

### What worked

- The earlier Phase 3-6 helpers composed cleanly.
- The no-overwrite sentinel `ErrMaterializeExist` maps naturally to HTTP `409`.
- Deterministic clock injection made the generated run ID test stable.

### What didn't work

- The unsupported materializer test initially assumed no run directory would exist after failure. The implementation creates the directory before dispatching to the scenario input materializer, so I changed the assertion to check that `output.db` was not created.

### What I learned

- Failure cleanup may deserve a future pass. Today, an unsupported scenario can leave an empty/partial run directory.
- We should either restrict the API list to materializable presets or mark incomplete presets before exposing start behavior for all catalog entries.

### What was tricky to build

The tricky part was ordering filesystem operations. The materializer must fail before overwriting existing runs, create enough parent directories for SQLite, and still preserve useful artifacts. The current order is safe for no-overwrite but does not yet perform transactional cleanup on later failures.

### What warrants a second pair of eyes

- Whether partial directory cleanup should happen automatically on materialization failure.
- Whether sanitized run IDs should reject changed IDs instead of silently replacing unsafe characters.
- Whether only `invoice-audit-v1` should be startable until Phase 10 completes other materializers.

### What should be done in the future

- Phase 8 should expose materializer operations through HTTP.
- Phase 9 should call dashboard start-run after materialization.

### Code review instructions

- Review `internal/presets/materializer.go`, especially no-overwrite and path handling.
- Review `internal/presets/materializer_test.go` for generated file assertions.
- Validate with `go test ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/materializer.go internal/presets/materializer_test.go
go test ./internal/presets ./...
```

## Step 10: Phase 8 Dashboard Preset API Routes

This step exposed the preset backend over dashboard HTTP routes. The API can now list presets, return preset details, preview a preset prompt/schema response, and materialize a preset run directory through the `/start` route.

Phase 8 intentionally stops at materialization. The `/start` route returns `202` with status `materialized`, but it does not yet submit the dashboard runtime command. That runtime launch integration remains Phase 9 so the `run_id == sessionstream.SessionId` invariant can be reviewed separately.

### Prompt Context

**User prompt (verbatim):** (see Step 7)

**Assistant interpretation:** Finish the requested Phase 5-8 slice by wiring preset catalog/preview/materialization into the dashboard API.

**Inferred user intent:** Make the preset backend usable by the frontend and ready for the next start-run integration phase.

**Commit (code):** 1c519d9 — "Add dashboard preset API routes"

### What I did

- Added `internal/api/dashboard_presets.go`.
- Added `WithPresetMaterializer` to `internal/api/server.go`.
- Mounted routes:
  - `GET /api/dashboard/presets`,
  - `GET /api/dashboard/presets/{presetId}`,
  - `POST /api/dashboard/presets/{presetId}/preview`,
  - `POST /api/dashboard/presets/{presetId}/start`.
- Added `MaterializeResult.ToSummary()`.
- Added API error mapping:
  - missing preset → `404`,
  - invalid params → `400` with field errors,
  - unsafe path → `400`,
  - duplicate materialization → `409`,
  - other materialization failures → `500`.
- Added `internal/api/dashboard_presets_test.go` covering list/detail/preview/start and error cases.
- Marked Phase 8 tasks complete.
- Ran `go test ./internal/api ./internal/presets ./...` successfully.

### Why

The UI ticket needs real endpoints to replace MSW fixtures. These routes provide the backend contract while keeping actual dashboard runtime launch as an explicit next phase.

### What worked

- The existing Go 1.22 `ServeMux` path variables made route mounting straightforward.
- Returning the preview DTO directly on validation errors gives the frontend schema summaries plus field errors in one response.
- The materializer dependency can be injected for tests or defaulted from the runtime runs dir.

### What didn't work

- No build/test failures in this phase.

### What I learned

- The current `StartPresetRunResponse` type is usable for a materialized-but-not-launched state, but Phase 9 should update `SessionID` and status once dashboard start integration is added.
- Keeping `/start` materialization-only for Phase 8 makes the remaining behavior boundary very clear.

### What was tricky to build

The tricky part was naming: `/start` normally implies a runtime run has begun, but Phase 8's scope ends at materialization. I made the response explicit with status `materialized`; Phase 9 will change that behavior to call the dashboard service and return a real session id.

### What warrants a second pair of eyes

- Whether `/start` should have been held back until Phase 9 instead of materializing only.
- Whether validation error responses should use `fields` or `fieldErrors`; preview uses `fieldErrors`, generic error mapping also emits `fieldErrors`.
- Whether unsupported presets should be hidden from list results until their materializers exist.

### What should be done in the future

- Phase 9 should call `dashboard.SubmitStartRun` after materialization.
- Phase 9 should preserve `run_id == sessionstream.SessionId` and pass generated `input.db`, `output.db`, and rendered prompt into the command.
- Add curl/devctl smoke docs after Phase 9.

### Code review instructions

- Review `internal/api/dashboard_presets.go` route behavior and error mapping.
- Review `internal/api/server.go` for route/option wiring.
- Review `internal/api/dashboard_presets_test.go` for expected HTTP contract.
- Validate with `go test ./internal/api ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/api/dashboard_presets.go internal/api/dashboard_presets_test.go internal/api/server.go internal/presets/types.go
go test ./internal/api ./internal/presets ./...
```

## Step 11: Phase 9 Preset Start-Run Integration

This step completed the backend bridge from preset materialization to the live dashboard runtime. The preset `/start` endpoint now materializes the input/output databases and artifacts, then submits a real `dashboardv1.StartRunCommand` through the dashboard service.

This means real progress is still carried by the existing sessionstream wiring: `dashboard.SubmitStartRun` submits a command to the sessionstream hub, the dashboard command handler calls `runtime.StartRun`, and runtime observer hooks publish run lifecycle, process output, and pi RPC events back into sessionstream projections and WebSocket fanout.

### Prompt Context

**User prompt (verbatim):** "ok, do it. 

did we also plan on using sessionsteram for the real progerss / is that still wired in?"

**Assistant interpretation:** Implement Phase 9 and confirm whether live progress still flows through sessionstream.

**Inferred user intent:** Turn preset start into a real live dashboard run, not just DB materialization, and verify the frontend can observe progress over the existing streaming path.

**Commit (code):** 1aaf804 — "Launch preset runs through dashboard service"

### What I did

- Updated `internal/api/dashboard_presets.go`.
- Changed `POST /api/dashboard/presets/{presetId}/start` to require an initialized dashboard service.
- Kept materialization as the first step.
- Built `dashboardv1.StartRunCommand` from the materialized result:
  - `RunId`,
  - `InputDbPath`,
  - `OutputDbPath`,
  - rendered `Prompt`,
  - generated `SessionPath`,
  - request options (`agent_image`, `pi_mode`, `no_docker`, `pi_home_path`, `pi_home_read_only`).
- Submitted the command via `s.dashboard.SubmitStartRun(ctx, sessionstream.SessionId(runID), cmd)`.
- Preserved `run_id == sessionstream.SessionId`.
- Updated API tests to create a real dashboard service and verify:
  - `202 Accepted`,
  - response status `starting`,
  - `sessionId == runId`,
  - generated DB files exist,
  - the runtime `runs` table contains the generated input/output DB paths.
- Marked most Phase 9 tasks complete; WebSocket smoke remains unchecked in the task list because existing WS tests already cover dashboard transport and this phase's API test verifies the command path into runtime.
- Ran `go test ./internal/api ./internal/dashboard ./internal/presets ./...` successfully.

### Why

The UI needs a single action that creates preset DBs and starts a live dashboard session. Phase 8 only materialized files; Phase 9 connects that materialized run to the existing sessionstream-backed dashboard runtime.

### What worked

- The existing dashboard command path already enforced the session invariant and runtime observer wiring.
- Passing the materialized paths into `StartRunCommand` made the runtime write into the same generated output DB that already contains preset provenance and scenario output tables.
- The test can verify run insertion synchronously because `runtime.StartRun` inserts the run before launching the async process.

### What didn't work

- No test/build failures in this phase.

### What I learned

- Sessionstream progress was not bypassed: preset start now enters through `dashboard.SubmitStartRun`, so real progress uses the same stream/WebSocket path as normal dashboard sessions.
- The async runtime process may fail later in tests if `pi`/Docker is unavailable, but the start path itself is validated synchronously before process execution.

### What was tricky to build

The tricky part was avoiding a parallel start path. The API could have called `runtime.StartRun` directly, but that would bypass dashboard command/event projection. Calling `dashboard.SubmitStartRun` keeps progress, snapshots, and WebSocket fanout on the existing sessionstream path.

### What warrants a second pair of eyes

- Whether a failed `SubmitStartRun` should remove the materialized run directory or leave it for debugging.
- Whether unsupported presets should be hidden from start until their materializers exist.
- Whether to add a dedicated preset WebSocket smoke test beyond the existing dashboard WS tests.

### What should be done in the future

- Wire the Web UI to the real preset start response and subscribe to `sessionId`/`runId` over the existing dashboard WebSocket.
- Add operational curl/devctl smoke documentation.
- Consider cleanup semantics for materialized-but-not-started failures.

### Code review instructions

- Review `internal/api/dashboard_presets.go`, especially `startPreset`.
- Review `internal/api/dashboard_presets_test.go` for the start-run assertions.
- Validate with `go test ./internal/api ./internal/dashboard ./internal/presets ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/api/dashboard_presets.go internal/api/dashboard_presets_test.go
go test ./internal/api ./internal/dashboard ./internal/presets ./...
```

## Step 12: Protobuf Migration Task Plan

This step changed the implementation plan in response to the decision to use protobuf now rather than hand-maintained Go/TypeScript DTO mirrors. The ticket now treats protobuf as the source of truth for the preset API contract, while still using JSON transport via `protojson` on the backend and `fromJson` from `@bufbuild/protobuf` in the frontend.

The plan deliberately does not preserve backwards compatibility with the temporary Phase 8/9 JSON DTOs. We can iterate quickly because both sides will be generated from the same `.proto` schema.

### Prompt Context

**User prompt (verbatim):** "ok, actually let's do proto now. It's not really churn if we generate the two sides of the code, isntead it's less code to modify. Plus we don't need backwards compatibility and can iterate quickly without having to do schema evolution or other backwards compatibility wrappers.

Create detailed tasks split in phases and add them to the ticket"

**Assistant interpretation:** Update the ticket task plan to insert a detailed protobuf migration track before further scenario/devctl/UI handoff work.

**Inferred user intent:** Make protobuf-generated Go/TypeScript code the shared API contract immediately, avoiding duplicate manual type maintenance.

### What I did

- Loaded the protobuf Go/TS schema exchange skill and references.
- Updated the ticket scope to note that protobuf codegen is tracked here even though UI component work remains in the UI ticket.
- Inserted detailed protobuf migration phases:
  - Phase 10: protobuf contract design,
  - Phase 11: Buf v2 Go + TypeScript code generation setup,
  - Phase 12: Go protobuf adapter layer,
  - Phase 13: REST API migration to protojson payloads,
  - Phase 14: frontend RTK Query migration to generated protobuf types,
  - Phase 15: MSW/Storybook protobuf fixture alignment,
  - Phase 16: end-to-end protobuf contract validation and cleanup.
- Renumbered the remaining future phases:
  - additional scenarios → Phase 17,
  - operational/devctl smoke support → Phase 18,
  - backend handoff to UI ticket → Phase 19.

### Why

Generated protobuf types reduce duplicated DTO maintenance across Go and TypeScript. The current API is young enough that we can replace the temporary JSON DTOs without compatibility shims.

### What worked

- The existing ticket had a clean phase structure, so the protobuf migration could be inserted before additional scenarios and handoff work.
- The protobuf skill clarified the expected pattern: Buf v2, generated Go + TS, protojson JSON, and frontend `fromJson` in RTK Query transforms.

### What didn't work

- N/A; this was planning-only.

### What I learned

- The repository currently has Buf v1 config and Go-only generation, so the protobuf migration needs an explicit Buf v2/codegen phase before schema use in frontend code.
- We should avoid unnecessary `int64` fields in the preset proto to reduce frontend `bigint` handling.

### What was tricky to build

The tricky part was preserving the existing backend/UI ticket split while acknowledging that generated TypeScript code belongs to the shared contract. The updated scope keeps UI component implementation in `CLAW-DASHBOARD-PRESET-UI`, but tracks proto-generated TypeScript and RTK Query migration in this backend contract ticket.

### What warrants a second pair of eyes

- Whether frontend RTK Query migration should stay in this backend contract ticket or be mirrored into the UI ticket as dependent tasks.
- Whether `PresetApiError` should be part of the proto now or whether generic `{error}` responses are acceptable during iteration.
- Whether `google.protobuf.Struct` is the right representation for free-form parameters, or if a stricter typed parameter-value message is preferable.

### What should be done in the future

- Start Phase 10 by drafting `proto/claw/presets/v1/presets.proto`.
- Mirror the relevant generated-type integration tasks into the UI ticket if a designer/frontend implementer will pick them up separately.

### Code review instructions

- Review `ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/tasks.md`, especially Phases 10-16.
- Check that Phase 13/14 preserve JSON transport but replace manual DTOs with generated protobuf types.

### Technical details

Reference skill loaded:

```text
protobuf-go-ts-schema-exchange
```

Key decisions recorded in the task plan:

- Buf v2 config with remote plugins.
- Go output remains under `internal/pb`.
- TypeScript output goes under `web/src/pb`.
- Backend emits protojson lowerCamel JSON.
- Frontend decodes with `fromJson` in RTK Query `transformResponse`.

## Step 13: Protobuf Schema, Code Generation, Adapters, API, and Frontend Wiring

This step started implementing the protobuf migration plan immediately. It added a preset API protobuf schema, upgraded Buf generation to emit both Go and TypeScript code, added Go adapter functions between existing domain structs and generated protobuf messages, migrated the preset REST API to protojson payloads, and updated the frontend RTK Query/MSW path to consume generated TypeScript protobuf types.

The transport remains JSON over HTTP. The change is that the JSON shape is now derived from protobuf (`protojson` lowerCamel field names) rather than separately maintained Go and TypeScript interfaces.

### Prompt Context

**User prompt (verbatim):** "go ahead. comit at appropriat eintervals, keep a diary as you work"

**Assistant interpretation:** Begin implementing the protobuf migration phases, commit at stable boundaries, validate as we go, and record the implementation in the diary.

**Inferred user intent:** Replace manually mirrored preset API DTOs with generated Go/TypeScript protobuf types as quickly as practical, without backwards-compatibility shims.

**Commit (code):** edd3cb6 — "Add preset protobuf schema and codegen"

**Commit (code):** f1a8518 — "Add preset protobuf adapters"

**Commit (code):** e10d746 — "Use protojson for preset API"

**Commit (code):** 32ca938 — "Use generated preset protobuf types in frontend"

### What I did

- Added `proto/claw/presets/v1/presets.proto`.
- Upgraded `buf.yaml` and `buf.gen.yaml` to Buf v2 syntax.
- Added Go generation for preset protobufs under `internal/pb/proto/claw/presets/v1`.
- Added TypeScript generation under `web/src/pb` for both existing dashboard proto and new preset proto.
- Added `@bufbuild/protobuf` to the frontend dependencies.
- Added `internal/presets/proto.go` with domain ↔ protobuf adapter functions.
- Added `internal/presets/proto_test.go` covering defaults, enum conversion, request conversion, field errors, and lowerCamel protojson output.
- Migrated `internal/api/dashboard_presets.go` to:
  - decode preview/start requests using `protojson.UnmarshalOptions{DiscardUnknown:false}`,
  - encode preset responses using `protojson.MarshalOptions{UseProtoNames:false}`,
  - return generated `presetv1.*` response messages.
- Updated `internal/api/dashboard_presets_test.go` to decode responses with `protojson` and assert lowerCamel JSON shape.
- Replaced frontend preset mirror types with generated protobuf imports plus UI helpers in `web/src/types/presets.ts`.
- Updated RTK Query preset endpoints to decode with `fromJson` in `transformResponse`.
- Updated preset launcher components to handle generated enum values.
- Updated MSW preset fixtures/handlers to return protojson-compatible lowerCamel JSON and typed fixture objects.
- Marked Phases 10-14 complete, and partially completed Phase 15 fixture alignment.

### Why

The preset API contract is now schema-first. Go and TypeScript consumers use generated code from the same `.proto` file, so field additions/renames are made once in the schema and propagated by `buf generate`.

### What worked

- Buf remote plugins generated both Go and TypeScript successfully.
- `protojson` and `fromJson` interoperate cleanly over normal JSON HTTP responses.
- Avoiding `int64` in the preset schema kept frontend code free of `bigint` handling.
- The existing frontend component structure needed only small enum/helper adjustments.

### What didn't work

- The first frontend typecheck after switching to generated types failed because generated protobuf message types include `$typeName`, enum fields are numeric in decoded objects, and `google.protobuf.Struct` request parameters are stricter than `Record<string, unknown>`.

Representative errors:

```text
src/components/molecules/ParameterField/ParameterField.tsx(2,10): error TS2724: '"@/types"' has no exported member named 'parameterTypeName'. Did you mean 'ParameterType'?
src/services/dashboardApi.ts(45,84): error TS2345: Argument of type 'unknown' is not assignable to parameter of type 'JsonValue'.
src/services/msw/presetFixtures.ts(9,5): error TS2322: Type 'string' is not assignable to type 'ParameterType'.
src/services/msw/presetFixtures.ts(37,7): error TS2322: Type '{ value: string; label: string; }' is not assignable to type 'ParameterOption'.
  Property '$typeName' is missing in type '{ value: string; label: string; }' but required in type 'Message<"claw.presets.v1.ParameterOption">'.
```

I fixed this by exporting UI helper functions, using generated enum helpers in components, casting raw JSON at the RTK/MSW decoding boundaries, and keeping form request bodies as plain camelCase JSON objects accepted by backend protojson.

- The API integration tests briefly used `noDocker: true` for preset starts, which allowed the asynchronous runtime path to invoke the local `pi` binary during tests and create stray `internal/api/data/input.db` and `internal/api/data/output.db` files. I removed the test artifacts and changed those requests back to the default Docker path so the test validates synchronous start/run insertion without exercising the local pi command.

### What I learned

- Generated TypeScript protobuf message types are not plain structural interfaces; fixture builders should use `fromJson`/`create` or remain explicitly raw JSON.
- `fromJson` belongs at RTK Query transform boundaries, not in components or Redux slices.
- For form state, `Record<string, unknown>` is still the right UI representation; it should be converted/cast only at the request boundary.

### What was tricky to build

The tricky part was crossing the boundary between generated wire types and existing UI widgets. The widgets want simple display behavior, while generated proto enums and messages are stricter. I added small view helpers (`parameterTypeName`, `difficultyLabel`, `buildInitialValues`) so widgets do not need to know proto enum names.

### What warrants a second pair of eyes

- Whether request mutation argument types in RTK Query should be stricter than `Record<string, unknown>` now or only after the form model settles.
- Whether `PresetApiError` should be used for all generic errors; some non-validation branches still use the older generic `{"error": ...}` helper.
- Whether generated dashboard TypeScript code in `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts` should be adopted next for existing dashboard events/types.

### What should be done in the future

- Finish Phase 15 by updating/validating all Storybook stories and optionally running `pnpm build-storybook`.
- Add Phase 16 end-to-end contract tests that emit protojson in Go and decode the same JSON in TS/Vitest.
- Remove remaining hand-written API mirror types after downstream UI code is fully migrated.

### Code review instructions

- Start with `proto/claw/presets/v1/presets.proto`.
- Review `buf.yaml` and `buf.gen.yaml` for generation configuration.
- Review `internal/presets/proto.go` and `internal/api/dashboard_presets.go` for backend conversion/encoding behavior.
- Review `web/src/services/dashboardApi.ts` and `web/src/types/presets.ts` for frontend generated-type usage.
- Validate with:
  - `buf lint`,
  - `buf generate`,
  - `go test ./...`,
  - `cd web && pnpm typecheck`,
  - `cd web && pnpm build`.

### Technical details

Commands run:

```bash
buf lint
buf generate
cd web && pnpm add @bufbuild/protobuf@^2.0.0
go test ./...
cd web && pnpm typecheck
cd web && pnpm build
go test ./internal/presets ./...
go test ./internal/api ./internal/presets ./...
```

Build warning preserved:

```text
(!) outDir /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/static/dist is not inside project root and will not be emptied.
Use --emptyOutDir to override.
```

## Step 14: Phase 15 Storybook/MSW Protobuf Validation

This step validated the protobuf-aligned MSW fixtures through the Storybook production build rather than adding a separate Vitest fixture decode test. The build exercises the Storybook story graph, generated protobuf imports, `@bufbuild/protobuf`, and the preset fixture modules used by Scenario Launcher stories.

I also added the Storybook build output directory to `.gitignore` so validation artifacts do not pollute future commits.

### Prompt Context

**User prompt (verbatim):** "no need for vitest decode tests honestly. continue"

**Assistant interpretation:** Skip the optional Vitest fixture decode test and continue validating the MSW/Storybook protobuf path using existing build checks.

**Inferred user intent:** Keep momentum without adding redundant tests; rely on Storybook/typecheck/build validation for fixture compatibility.

### What I did

- Ran `cd web && pnpm build-storybook` successfully.
- Confirmed Storybook builds with generated protobuf imports and protobuf-shaped preset fixtures.
- Removed generated `web/storybook-static/` artifacts after validation.
- Added `web/storybook-static/` to `.gitignore`.
- Marked the Phase 15 Storybook build validation task complete.

### Why

The generated protobuf fixtures are already decoded by `fromJson` in the fixture module and by RTK Query in app code. Storybook build validation is the practical check that the stories and MSW setup remain bundle-compatible.

### What worked

- Storybook built successfully with `@bufbuild/protobuf` and generated preset protobuf modules.
- Existing stories compiled against the updated generated-type aliases and helpers.

### What didn't work

- `pnpm build-storybook` produced normal Storybook/Vite warnings:
  - Storybook runtime uses `eval` internally,
  - some chunks are larger than 500 kB.
- The build output was untracked, so I removed it and added `web/storybook-static/` to `.gitignore`.

### What I learned

- Generated protobuf modules add a visible Storybook chunk (`presets_pb-...js`), but the build still succeeds.
- Storybook build output should be ignored just like Vite/static build output.

### What was tricky to build

The tricky part was treating Storybook output as validation-only. The build creates many generated files under `web/storybook-static`; those should not be committed because they are reproducible artifacts.

### What warrants a second pair of eyes

- Whether the remaining unchecked Phase 15 story-expansion tasks should be kept as future UI-ticket work or completed in this backend contract ticket.
- Whether chunk-size warnings warrant code-splitting later.

### What should be done in the future

- Add explicit Storybook stories for duplicate start conflicts and preset detail selection if the UI ticket needs them.
- Phase 16 should update docs/examples to say protobuf schema is the source of truth.

### Code review instructions

- Review `.gitignore` for the new `web/storybook-static/` ignore rule.
- Review `tasks.md` Phase 15 validation status.
- Validate with `cd web && pnpm build-storybook`.

### Technical details

Command run:

```bash
cd web && pnpm build-storybook
```

Notable warnings:

```text
Use of eval in "@storybook/core/dist/preview/runtime.js" is strongly discouraged...
(!) Some chunks are larger than 500 kB after minification.
```

## Step 15: Phases 17-19 Additional Scenarios, Smoke Docs, and UI Handoff

This step completed the requested wrap-up phases after the protobuf migration. Support Triage and Inventory Reorder now have deterministic input DB materializers, the operational runbook includes preset curl/WebSocket smoke commands, and the UI handoff document describes the generated protobuf contract and protojson endpoint shapes.

The preset backend now has three materializable scenarios exposed by the catalog and all three flow through the same materializer/output DB/sessionstream start path.

### Prompt Context

**User prompt (verbatim):** "ok, 17 - 18, then write the handoff document. continue committing at appropriate intervals, keeping a diary"

**Assistant interpretation:** Implement the remaining backend scenario and operational documentation phases, then produce the final UI/backend handoff document, with commits and diary updates.

**Inferred user intent:** Finish the backend preset contract enough for frontend/UI implementation to proceed from a clear, documented protobuf API.

**Commit (code):** 97a4bff — "Add support and inventory preset materializers"

**Commit (docs):** 9cc163d — "Document preset API smoke workflow"

### What I did

- Added `internal/presets/support_inventory.go`.
- Implemented `MaterializeSupportTriageInput` with deterministic customers, tickets, and known issues.
- Implemented `MaterializeInventoryReorderInput` with deterministic products, inventory, and sales forecasts.
- Updated the materializer dispatch so these presets are startable:
  - `support-triage-v1`,
  - `inventory-reorder-v1`.
- Added `internal/presets/support_inventory_test.go` covering row counts and representative edge cases.
- Updated the old unsupported-materializer test to use a custom unknown preset instead of Support Triage.
- Added preset API smoke commands to `DEVCTL.md`:
  - list presets,
  - preview Invoice Audit,
  - start Invoice Audit,
  - subscribe to the returned sessionstream run id.
- Documented generated DB layout and cleanup policy.
- Added `design/02-protobuf-api-handoff-to-ui.md` with:
  - generated Go/TS files,
  - frontend imports,
  - endpoint examples,
  - protojson request/response examples,
  - error response guidance,
  - currently materializable scenarios,
  - MSW guidance,
  - validation commands.
- Marked Phases 17, 18, and 19 complete except the optional “one more scenario if time permits” item.

### Why

The UI handoff is much more useful if every catalog preset can actually be started. Adding Support Triage and Inventory Reorder materializers removes the “coming soon” ambiguity and gives designers multiple real scenario cards to exercise.

### What worked

- The generic SQLite helpers made adding new scenario materializers straightforward.
- The existing catalog entries were already close enough to materializable schemas; only seed data and dispatch were missing.
- `go test ./...` caught the stale unsupported-materializer assumption immediately.

### What didn't work

- `TestMaterializerRejectsUnsupportedMaterializer` failed after Support Triage became materializable:

```text
--- FAIL: TestMaterializerRejectsUnsupportedMaterializer (0.13s)
    materializer_test.go:72:
        Error: An error is expected but got nil.
```

I fixed it by changing the test to use a custom `custom-v1` preset that has a schema and prompt but no registered input materializer.

- The first version of that custom test failed earlier at prompt rendering because the custom preset lacked a prompt template:

```text
"preset \"custom-v1\" has no prompt template" does not contain "does not have an input materializer"
```

I fixed it by adding a simple `PromptTemplate` and output schema to the custom test preset.

### What I learned

- Once all default catalog presets are materializable, the catalog can safely expose them without a separate `materializable` flag for v1.
- The unsupported materializer test is still valuable, but it must use a deliberately custom preset now.

### What was tricky to build

The tricky part was keeping the added scenarios deterministic but still parameter-influenced. Support Triage filters the ticket set when `priority_customers_only` is true; Inventory Reorder filters inventory rows when `warehouse` is `east` or `west`. This gives parameters visible effects without making tests flaky.

### What warrants a second pair of eyes

- Whether Support/Inventory seed data is rich enough for a good demo or should be expanded in a follow-up.
- Whether generic error responses should be fully protobuf-shaped before UI implementation begins.
- Whether the UI handoff examples should be copied into the UI ticket directly or referenced from there.

### What should be done in the future

- Optionally add a fourth scenario such as `security-alert-v1` or `data-quality-v1`.
- Consider adding devctl dynamic commands for preset smoke tests rather than only documented curl examples.
- UI implementers should now wire against the generated protobuf types and protojson examples in the handoff doc.

### Code review instructions

- Review `internal/presets/support_inventory.go` and `internal/presets/support_inventory_test.go` first.
- Review `DEVCTL.md` preset smoke commands.
- Review `design/02-protobuf-api-handoff-to-ui.md` for frontend contract accuracy.
- Validate with `go test ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/presets/support_inventory.go internal/presets/support_inventory_test.go internal/presets/materializer.go internal/presets/materializer_test.go
go test ./internal/presets ./internal/api ./...
go test ./...
```

## Step 16: Backend-Only Legacy Cleanup After Protobuf Migration

This step documented the post-protobuf cleanup strategy and performed the backend-only cleanup that does not require frontend coordination. The wire contract remains protobuf-shaped JSON; only internal Go DTO wrappers and old JSON-shape tests were removed.

The cleanup keeps the domain model intact for catalog, validation, prompt rendering, SQLite generation, and materialization, while removing redundant API response DTO mirrors that duplicated generated protobuf messages.

### Prompt Context

**User prompt (verbatim):** "ok, create a detailed guide / document for all these tasks, so we can refer ot them later, and then do the no coordination needed ones. (backend only)"

**Assistant interpretation:** Record a detailed cleanup guide separating backend-only work from frontend-coordinated work, then implement the backend-only cleanup immediately.

**Inferred user intent:** Avoid losing cleanup decisions while safely reducing redundant backend code without breaking frontend/API behavior.

**Commit (code):** c7c3230 — "Remove legacy preset API DTOs"

### What I did

- Created/updated `design/03-legacy-cleanup-guide.md` with cleanup buckets:
  - safe backend-only cleanup,
  - frontend-visible cleanup requiring coordination,
  - larger legacy removals requiring explicit product/operator decision.
- Removed redundant Go API DTOs from `internal/presets/types.go`:
  - `PresetListResponse`,
  - `PresetDetailResponse`,
  - `StartPresetRunResponse`,
  - `MaterializeSummary`,
  - `MaterializeResult.ToSummary()`.
- Kept domain structs such as `Preset`, `PresetSummary`, `PreviewResult`, `MaterializeResult`, and validation/schema types.
- Simplified protobuf adapters in `internal/presets/proto.go`:
  - `PresetSummariesToProto([]PresetSummary)`,
  - `PresetDetailToProto(Preset)`,
  - direct `StartPresetRunResponseToProto(...)`,
  - direct `MaterializeResultToProtoSummary(MaterializeResult)`.
- Updated `internal/api/dashboard_presets.go` to build protobuf responses directly without legacy DTO wrappers.
- Replaced old hand-written JSON DTO tests in `internal/presets/types_test.go` with domain helper tests.
- Updated `internal/presets/proto_test.go` for the direct protobuf response helper.
- Ran `go test ./internal/presets ./internal/api ./...` successfully.

### Why

Generated protobuf messages are now the API contract. Keeping hand-written Go response DTOs increases maintenance cost and creates another place for contract drift. Removing them is backend-internal because the HTTP JSON responses are still emitted from the same protobuf messages.

### What worked

- The cleanup removed more code than it added while preserving all tests.
- The domain/API separation is clearer: domain structs remain internal; API messages are generated protobuf types.
- API handlers now call adapter helpers directly with domain values.

### What didn't work

- No test/build failures in this cleanup step.

### What I learned

- `PresetSummary` is still useful as a domain/catalog summary, even though protobuf owns the wire response.
- Old JSON tests were the main remaining backend artifact from the pre-protobuf API contract.

### What was tricky to build

The tricky part was deciding what was truly legacy. Removing all preset structs would have pushed protobuf into the business logic, which would make validation/materialization less clean. I only removed API wrapper DTOs and kept domain objects.

### What warrants a second pair of eyes

- Whether `PresetSummary` should remain long-term or eventually be replaced by a domain method that directly emits `presetv1.PresetSummary`.
- Whether generic preset errors should be normalized to `PresetApiError` now or coordinated with frontend first as documented.

### What should be done in the future

- Coordinate frontend-visible cleanup before removing TypeScript aliases or changing generic error response shapes.
- Decide separately whether to remove embedded fallback HTML/JS and `/v1/runs` polling APIs.

### Code review instructions

- Review `internal/presets/types.go` to confirm only API wrapper DTOs were removed.
- Review `internal/presets/proto.go` for direct protobuf construction.
- Review `internal/api/dashboard_presets.go` to confirm wire responses still use protojson.
- Validate with `go test ./internal/presets ./internal/api ./...`.

### Technical details

Command run:

```bash
go test ./internal/presets ./internal/api ./...
```

## Step 17: Frontend/Backend Integration Handoff Update

This step updated the protobuf API handoff document with a concrete sequence for bringing the React frontend and Go backend together. The new section starts from `devctl up`, verifies the Vite proxy, describes RTK Query hook usage, explains preview/start behavior, and ends with selecting the returned `runId` so the existing sessionstream WebSocket path shows live progress.

The document now also includes an acceptance checklist and known integration caveats so frontend implementers can validate the real backend path without guessing which pieces are mocked, protobuf-generated, or sessionstream-driven.

### Prompt Context

**User prompt (verbatim):** "ok, how do we bring fronend and backend together now? can you update the handoff document?"

**Assistant interpretation:** Explain the concrete integration path and update the existing UI handoff document with actionable steps.

**Inferred user intent:** Give the frontend/UI team a practical runbook for switching from MSW/storybook work to the real backend preset endpoints and live sessionstream progress.

### What I did

- Updated `design/02-protobuf-api-handoff-to-ui.md`.
- Added a new “Bringing frontend and backend together” section.
- Documented:
  - devctl fullstack/backend startup commands,
  - Vite proxy smoke check,
  - RTK Query hook usage,
  - preview request/response handling,
  - field error mapping,
  - start request handling,
  - selecting/subscribing to returned `runId`,
  - generated artifact path display,
  - sessionstream/WebSocket live progress behavior,
  - Storybook/MSW vs real-backend testing boundaries.
- Added an integration acceptance checklist.
- Added known caveats around legacy generic errors, `Struct` form state, protobuf enum helpers, and avoiding hand-written mirror interfaces.

### Why

The backend contract is now ready, but the frontend team needs a concrete “how to wire it” guide rather than just endpoint definitions. This update bridges that gap.

### What worked

- The existing handoff doc already had endpoint examples, so the new integration section could focus on workflow and acceptance criteria.
- The current frontend already has most hooks and MSW/protobuf infrastructure in place, so the doc can reference real file paths and hooks.

### What didn't work

- N/A; documentation-only update.

### What I learned

- The key integration concept to emphasize is that preset `/start` is not the progress channel; it returns the session id, then the existing dashboard WebSocket/sessionstream path carries progress.

### What was tricky to build

The tricky part was describing the boundary between Storybook/MSW design work and real backend integration. The doc now recommends keeping Storybook mocked and using the Vite app plus backend profile for live integration testing.

### What warrants a second pair of eyes

- Whether frontend implementers want the acceptance checklist mirrored into the UI ticket tasks.
- Whether generic error normalization should be done before UI integration begins.

### What should be done in the future

- If the UI team asks for it, copy the acceptance checklist into `CLAW-DASHBOARD-PRESET-UI/tasks.md`.
- Consider adding a short screenshot-based manual QA checklist after the first live integration pass.

### Code review instructions

- Review `design/02-protobuf-api-handoff-to-ui.md`, especially “Bringing frontend and backend together”.
- Confirm the documented hook names match `web/src/services/dashboardApi.ts`.
- Confirm the sessionstream invariant `sessionId == runId` remains true.

### Technical details

No code validation was needed; this was a documentation-only change.

## Step 18: Document and Enforce Preset-HTTP vs Dashboard-WebSocket Type Split

This step incorporated UI-team feedback that dashboard WebSocket entity types must remain hand-written JSON interfaces rather than generated protobuf TypeScript messages. The fix removes the generated dashboard TypeScript artifact, limits future TypeScript protobuf generation to preset API types, and documents the architectural split in the UI handoff and cleanup guide.

Preset HTTP endpoints still use generated protobuf TypeScript and `fromJson`. Dashboard WebSocket snapshots/entities still use the existing hand-written `web/src/types/dashboard.ts` model because that is what the WebSocket transport actually delivers.

### Prompt Context

**User prompt (verbatim):** "Can we fix that:                                                         
 Key finding: Dashboard entity types (ClawRunEntity, etc.) must remain hand-written, not protobuf-generated. The reason:               
 - Protobuf Message<T> uses bigint for int64 fields and requires $typeName                                                             
 - WebSocket delivers plain JSON with number values and no $typeName                                                                   
 - These are incompatible — attempting the migration produced 20+ TypeScript errors                                                    
                                                                                                                                        
 This is a deliberate architectural split:                                                                                             
 - HTTP preset endpoints → protobuf fromJson() with generated types ✅                                                                 
 - WebSocket dashboard entities → plain JSON with hand-written types ✅                                                                 
                                                                                      

(feedbac kfrom UI team)"

**Assistant interpretation:** Apply the UI team's architectural finding to codegen configuration and documentation so future work does not attempt to use generated dashboard protobuf TS types for WebSocket entities.

**Inferred user intent:** Prevent repeated frontend migration mistakes and make the intended type split explicit in the repo.

### What I did

- Updated `buf.gen.yaml` so the TypeScript generation plugin only emits `claw.presets.v1.*` types.
- Removed `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts`.
- Kept Go generation for dashboard protobufs intact because the backend dashboard/sessionstream service uses those messages internally.
- Updated `design/02-protobuf-api-handoff-to-ui.md` with an explicit architectural split:
  - preset HTTP API = protobuf-generated TS + `fromJson`,
  - dashboard WebSocket entities = hand-written plain JSON TS types.
- Updated `design/03-legacy-cleanup-guide.md` to state that hand-written dashboard WebSocket/entity types are not legacy.
- Updated `tasks.md` Phase 11 wording to say TypeScript protobuf generation is preset-only.
- Validated with:
  - `buf lint`,
  - `buf generate`,
  - `go test ./...`,
  - `cd web && pnpm typecheck`,
  - `cd web && pnpm build`.

### Why

The generated dashboard TypeScript file was unused and misleading. It suggested a future migration path that is incompatible with the current WebSocket transport. Removing it and constraining Buf generation makes the split enforceable, not just documented.

### What worked

- Buf v2 plugin `types` filtering let us keep Go generation broad while limiting TypeScript generation to preset API messages.
- Frontend typecheck/build passed after removing the generated dashboard TS artifact, proving current frontend code still relies on the correct hand-written dashboard types.

### What didn't work

- No failures in this step.

### What I learned

- The key incompatibility is not just naming; generated TypeScript protobuf `Message<T>` types carry runtime shape expectations (`$typeName`) and `int64` as `bigint`, neither of which matches the sessionstream WebSocket JSON payloads.
- Protobuf is appropriate for preset HTTP request/response contracts, but not automatically appropriate for every JSON-bearing channel in the app.

### What was tricky to build

The tricky part was avoiding over-correction. We should not stop generating dashboard Go protobufs, because backend command/event projection still uses them. The fix only removes dashboard TypeScript generation.

### What warrants a second pair of eyes

- Whether `buf.gen.yaml` type filtering is the preferred long-term approach, or whether separate generation configs should be introduced for backend and frontend.
- Whether the UI team wants a short note added directly to `web/src/types/dashboard.ts` as well.

### What should be done in the future

- If the WebSocket transport is ever redesigned to emit protobuf-shaped JSON or binary protobuf, revisit this split deliberately.
- Until then, keep dashboard WebSocket reducers and entity types plain JSON.

### Code review instructions

- Review `buf.gen.yaml` and confirm the TS plugin lists only `claw.presets.v1.*` types.
- Confirm `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts` is removed.
- Review handoff/cleanup docs for the architectural split.
- Validate with `buf generate && cd web && pnpm typecheck`.

### Technical details

Commands run:

```bash
buf lint
buf generate
go test ./...
cd web && pnpm typecheck
cd web && pnpm build
```
