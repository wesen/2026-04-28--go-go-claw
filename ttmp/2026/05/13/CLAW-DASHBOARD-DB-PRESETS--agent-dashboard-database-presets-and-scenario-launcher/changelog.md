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

