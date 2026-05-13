# Changelog

## 2026-05-13

- Initial workspace created


## 2026-05-13

Step 1: Created preset launcher ticket, intern-facing design guide, phased tasks, and diary

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/01-database-presets-and-scenario-launcher-design.md — Primary design document
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/reference/01-diary.md — Diary for the ticket


## 2026-05-13

Uploaded CLAW DB Presets Scenario Launcher Design bundle to reMarkable at /ai/2026/05/13/CLAW-DASHBOARD-DB-PRESETS

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/01-database-presets-and-scenario-launcher-design.md — Uploaded design source


## 2026-05-13

Step 2: Split backend and UI tracks; expanded backend-only phases and created CLAW-DASHBOARD-PRESET-UI

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/tasks.md — Backend-only phased implementation plan
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-PRESET-UI--agent-dashboard-preset-launcher-ui/design/01-graphic-designer-getting-started-guide.md — Parallel UI designer guide


## 2026-05-13

Phase 1: Added internal/presets type model, JSON DTO shape tests, and completed backend type foundation (commit 5960609)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/types.go — Core preset
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/types_test.go — JSON shape and error wrapping tests


## 2026-05-13

Phase 2: Added preset catalog, parameter validation, and initial scenario metadata for invoice/support/inventory (commit e3fcf07)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/catalog.go — Catalog registration/list/get helpers
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/scenarios.go — Initial preset metadata
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/validation.go — Parameter default expansion and validation


## 2026-05-13

Phase 3: Added text/template prompt rendering and side-effect-free preset preview responses (commit 5f1a810)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/preview.go — Prompt rendering and catalog preview implementation
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/preview_test.go — Preview behavior tests


## 2026-05-13

Phase 4: Added safe SQLite generated DB helpers, schema application, seed insertion, provenance tables, and path traversal tests (commit 43d270e)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/sqlite.go — Generated SQLite open/schema/seed/provenance helpers
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/sqlite_test.go — SQLite helper safety and schema tests


## 2026-05-13

Phase 5: Added Invoice Audit deterministic seed materializer and edge-case tests (commit a86fe2c)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/invoice_audit.go — Invoice Audit seed generation
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/invoice_audit_test.go — Invoice edge-case tests


## 2026-05-13

Phase 6: Initialized output DBs with run-log schema, preset provenance, scenario tables, and preset_runs (commit e8aadd5)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/output.go — Output DB initialization


## 2026-05-13

Phase 7: Added preset materialization service with run directories, DB artifacts, prompt/preset files, and overwrite checks (commit cd69263)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/materializer.go — Materialization service
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/materializer_test.go — Materializer tests


## 2026-05-13

Phase 8: Added dashboard preset list/detail/preview/start API routes and tests (commit 1c519d9)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_presets.go — Preset API routes
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_presets_test.go — Preset API tests


## 2026-05-13

Phase 9: Preset /start now materializes DBs then launches through dashboard.SubmitStartRun/sessionstream with run_id == session id (commit 1aaf804)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_presets.go — Preset start-run integration
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_presets_test.go — Preset start-run integration test


## 2026-05-13

Planning: Added phased protobuf Go/TypeScript contract migration plan before remaining scenario/devctl/handoff work

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/buf.gen.yaml — Existing Go-only Buf config to update during Phase 11
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/buf.yaml — Existing Buf v1 config to update during Phase 11
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/tasks.md — Phases 10-16 protobuf migration tasks


## 2026-05-13

Phases 10-14: Added preset protobuf schema/codegen, Go adapters, protojson REST API responses, and frontend RTK Query generated-type decoding (commits edd3cb6, f1a8518, e10d746, 32ca938)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_presets.go — Protojson preset API
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/proto.go — Domain/protobuf adapter layer
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/proto/claw/presets/v1/presets.proto — Preset API protobuf schema
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/dashboardApi.ts — RTK Query fromJson decoding


## 2026-05-13

Testing: Adjusted preset API tests to avoid local no-docker pi execution and removed stray generated DB artifacts (commit 68d94bc)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_presets_test.go — Preset API test start options


## 2026-05-13

Phase 15: Validated protobuf-aligned MSW/Storybook build and ignored Storybook build output

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/.gitignore — Ignore Storybook build output
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/tasks.md — Phase 15 validation status


## 2026-05-13

Phases 17-19: Added Support Triage and Inventory Reorder materializers, preset smoke docs, and protobuf API handoff document (commits 97a4bff, 9cc163d)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/DEVCTL.md — Preset API smoke commands and generated DB layout
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/support_inventory.go — Support and inventory deterministic seed materializers
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/02-protobuf-api-handoff-to-ui.md — UI protobuf API handoff


## 2026-05-13

Cleanup: Removed backend-only legacy preset API DTO wrappers and old JSON DTO tests while preserving protojson wire shape (commit c7c3230)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_presets.go — Preset handlers use direct protobuf adapters
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/proto.go — Direct protobuf response adapters
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/types.go — Removed redundant API response DTOs


## 2026-05-13

Docs: Expanded protobuf API handoff with concrete frontend/backend integration sequence and acceptance checklist

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/02-protobuf-api-handoff-to-ui.md — Frontend/backend integration sequence


## 2026-05-13

Fix: Enforced frontend type split by limiting TS protobuf generation to presets and documenting dashboard WebSocket entities as hand-written JSON types

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/buf.gen.yaml — TS protobuf generation restricted to claw.presets.v1 types
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/02-protobuf-api-handoff-to-ui.md — Architectural split documented
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-DB-PRESETS--agent-dashboard-database-presets-and-scenario-launcher/design/03-legacy-cleanup-guide.md — Dashboard hand-written TS types documented as not legacy

