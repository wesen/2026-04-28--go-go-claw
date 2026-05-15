# Changelog

## 2026-05-14

- Initial workspace created


## 2026-05-14

Created initial timeline UX/sessionstream protobuf implementation guide, task list, diary, and inventory reorder RPC evidence.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/01-timeline-ux-and-sessionstream-protobuf-implementation-guide.md — Primary implementation guide
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md — Diary for ticket creation and investigation


## 2026-05-14

Validated ticket docs and uploaded the timeline UX guide bundle to reMarkable at /ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md — Records doc validation and reMarkable upload
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/sources/01-inventory-reorder-rpc-evidence.md — Evidence source included in upload bundle


## 2026-05-14

Added cleanup guide for replacing Claw-local WebSocket protobuf adapter with generic sessionstream transport and removing legacy dashboard complexity.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md — New cleanup design and implementation guide
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md — Diary records cleanup guide creation


## 2026-05-14

Uploaded the sessionstream cleanup guide bundle to reMarkable at /ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/02-sessionstream-cleanup-and-legacy-removal-implementation-guide.md — Uploaded cleanup guide source
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md — Records upload step


## 2026-05-14

Implemented sessionstream cleanup and timeline rendering fixes: generic WS transport, removed legacy polling routes/UI, mandatory dashboard service, ordinal ordering, markdown thinking, tool arguments, code CSS, and layout fixes.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/server.go — Legacy polling API and inline UI removed
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/service.go — Now uses generic sessionstream websocket transport
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md — Diary records implementation commits
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/App.tsx — Timeline now sorts selected-run entities by sessionstream ordinals
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/ToolCard/ToolCard.tsx — Tool arguments/results rendering polished


## 2026-05-14

Completed remaining timeline UX tasks: thinking timestamps, Storybook fixtures, full validation, and browser smoke against the inventory reorder run.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/projector.go — Projects thinking created/updated timestamps
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/proto/claw/dashboard/v1/dashboard.proto — Added thinking entity timestamp fields
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md — Records final implementation and smoke validation
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/ThinkingCard/ThinkingCard.tsx — Renders thinking timestamp and markdown
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/Timeline/Timeline.stories.tsx — Interleaved timeline Storybook fixture


## 2026-05-14

Added design guide for timeline debuggability/export pass, including entity IDs, ToolCard redesign, frontend stream recording, backend artifact exports, and full debug ZIP bundles.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/03-timeline-debuggability-and-export-implementation-guide.md — New intern-facing implementation guide
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/tasks.md — Added follow-up implementation phases 12-16


## 2026-05-14

Uploaded timeline debuggability/export guide to reMarkable at /ai/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX/CLAW_Timeline_Debug_Export_Guide.pdf.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/design/03-timeline-debuggability-and-export-implementation-guide.md — Uploaded to reMarkable


## 2026-05-14

Phase 12: Added developer toggle for timeline entity IDs, ordinals, run IDs, and tool call IDs (commit 835aaa9).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/DashboardShell/DashboardShell.tsx — Exposes developer entity ID toggle
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/Timeline/Timeline.tsx — Renders entity metadata strips
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/store/dashboardSlice.ts — Stores showEntityIds debug toggle


## 2026-05-14

Phase 13: Redesigned ToolCard around command preview, call IDs, structured argument/result sections, and tested tool result parsing (commit ad2a161).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/ToolCard/ToolCard.tsx — Prominent tool call/result layout
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/ToolCard/toolParsing.test.ts — Parser coverage for bash args and result shapes
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/ToolCard/toolParsing.ts — Structured tool argument/result parser


## 2026-05-14

Phase 14: Added opt-in frontend stream debug recording and JSON download controls (commit dbe8939).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/DashboardShell/DashboardShell.tsx — Developer controls for stream recording and JSON download
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/ws/streamDebug.ts — Frontend stream recorder and JSON export
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/ws/wsManager.ts — Records lifecycle


## 2026-05-14

Phase 15: Added backend dashboard export endpoints for timeline JSON/YAML, session JSONL, RPC events, artifacts, and full ZIP bundles (commit 9b618fb).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_exports.go — Dashboard timeline/artifact/RPC/ZIP export API
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/server.go — Mounts dashboard export routes
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/service.go — Exposes configured hydration SQLite path for export


## 2026-05-14

Phase 16: Added run export menu, validated exports with inventory reorder run, migrated legacy hydration DB schema, and hid duplicate tool-result messages (commits 786e544, d2879ff, f20face).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/frame_mapper.go — Suppresses future duplicate toolResult messages
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/service.go — Legacy hydration DB schema migration
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/RunExportMenu/RunExportMenu.tsx — Run export menu UI
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/Timeline/Timeline.tsx — Hides persisted duplicate toolResult message cards
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/exportUrls.ts — Dashboard export URL builder


## 2026-05-15

Removed Claw-local hydration DB migration, deleted the stale local dashboard-sessionstream.db, and validated sessionstream recreates the current schema (commit 264420b).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/service.go — Removed legacy hydration schema migration
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/14/CLAW-DASHBOARD-TIMELINE-UX--dashboard-timeline-visual-fixes-and-sessionstream-protobuf-polish/reference/01-diary.md — Records deletion-and-recreate policy for stale local hydration DBs

