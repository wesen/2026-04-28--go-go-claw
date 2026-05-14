# Changelog

## 2026-05-12

- Initial workspace created


## 2026-05-12

Created comprehensive design doc for streaming agent dashboard: protobuf schema, sessionstream hub integration, React/RTK Query/Storybook frontend, phased implementation plan. Created investigation diary with evidence-backed architecture mapping.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/12/CLAW-STREAMING-DASHBOARD--streaming-agent-dashboard-with-sessionstream-protobuf-react-rtk-storybook/design/01-streaming-agent-dashboard-architecture-and-implementation-guide.md — Primary design deliverable


## 2026-05-12

Updated design document to V2 after senior architecture review: added run_id==session_id invariant, hybrid dashboard/run sessions, entity-wrapper UI events, shared projector pattern, pi_mode/GetRunStateCommand, run-vs-agent lifecycle split, raw-frame entity, replay and os-chat reuse open questions.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/12/CLAW-STREAMING-DASHBOARD--streaming-agent-dashboard-with-sessionstream-protobuf-react-rtk-storybook/design/01-streaming-agent-dashboard-architecture-and-implementation-guide.md — V2 architecture review and schema corrections


## 2026-05-12

Replaced mixed frontend/backend tasks with a backend-only phased implementation plan and started implementation diary Step 3.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/12/CLAW-STREAMING-DASHBOARD--streaming-agent-dashboard-with-sessionstream-protobuf-react-rtk-storybook/tasks.md — Backend-only phased task plan


## 2026-05-12

Phase 1 complete: added claw dashboard protobuf schema, buf config, generated Go protobuf code, and validated with buf lint plus go test ./....

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/proto/claw/dashboard/v1/dashboard.proto — Backend protobuf contract for dashboard commands


## 2026-05-12

Phase 2 complete: added dashboard schema name constants, schema registration, registry tests, and sessionstream dependency with validation via go test ./internal/dashboard ./....

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/schema.go — Registers dashboard protobuf payloads with sessionstream


## 2026-05-12

Phase 3 complete: added shared dashboard projector, UI/timeline projection adapters, and parity tests for entity-wrapper UI events.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/projector.go — Shared pure projection helper for dashboard events


## 2026-05-12

Phase 4 complete: added pi RPC frame mapper, immediate coalescer seam, raw-frame fallback, and frame mapping tests.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/frame_mapper.go — Maps pi RPC JSONL frames to typed dashboard events


## 2026-05-12

Phase 5 complete: added runtime observer hooks for lifecycle, process output, and RPC frames while preserving legacy SQLite writes.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/runtime/observer.go — Runtime observer interface and safe notification hooks


## 2026-05-12

Phase 6 complete: added dashboard service owning sessionstream Hub/WS/store/runtime, command handlers, runtime observer bridge, run/session id enforcement, and service tests.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/service.go — Dashboard service and sessionstream hub wiring


## 2026-05-12

Phase 7 complete: mounted dashboard HTTP/WebSocket API routes, added snapshot JSON encoding, exposed stop/abort endpoints with explicit unsupported responses, wired the serve command to initialize the dashboard service with a SQLite hydration store, and added API compatibility tests. Code commit: 1b96a7b6cd3c9f5068ebd919c0689283fd7c81a2.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard.go — Dashboard session, snapshot, control, and websocket HTTP handlers
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/server.go — API route mounting for dashboard and legacy endpoints
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/commands/root.go — Serve command dashboard service initialization


## 2026-05-12

Phase 8 complete: converted `serve` to a Glazed command, added dashboard operational flags (`--dashboard-db`, `--dashboard-dsn`, `--disable-dashboard`), validated serve help and a local HTTP/WebSocket smoke test, and wrote the frontend designer handoff. Code commit: a09e8265ee38b16de9a000dd9f9eae4c20640a5b.

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/commands/root.go — Glazed serve command and dashboard operational flags
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/12/CLAW-STREAMING-DASHBOARD--streaming-agent-dashboard-with-sessionstream-protobuf-react-rtk-storybook/design/02-frontend-designer-handoff.md — Frontend API/entity/WebSocket implementation handoff


## 2026-05-12

Steps 12-13: Frontend MSW/RTK Query scaffold, remaining components (StartRunForm, DashboardShell, DebugPane, RunHeader), macOS1 theme integration, App shell wiring (commits f890e78, c14d116)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/App.tsx — Wired wsManager
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/app/macos1-bridge.css — macOS1 theme bridge for claw dashboard
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/dashboardApi.ts — RTK Query API slice for dashboard HTTP endpoints
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/services/msw/fixtures.ts — Shared MSW mock data for all entity types


## 2026-05-12

Step 14: Convert all component CSS to macos1 theme tokens, remove inline styles (commit ded4a27)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/atoms/StatusDot/StatusDot.css — Tokenized to --hc-* vars
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/DashboardShell/DashboardShell.css — Removed inline styles


## 2026-05-12

Step 15: Validate macos1 Storybook visuals, add responsive layout polish, verify pnpm build, ignore static/dist (commits 445ae25, 3aaeff6)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/.gitignore — Ignore generated static/dist build output
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/molecules/StartRunForm/StartRunForm.css — Mobile touch-target and full-width form controls
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/components/organisms/DashboardShell/DashboardShell.css — Responsive shell stacking and mobile padding


## 2026-05-12

Step 16: Add automated dashboard WebSocket integration test for hello/subscribe/snapshot/ping flow (commit d71cf87)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard_ws_test.go — Black-box WebSocket route integration test


## 2026-05-12

Step 17: Add devctl fullstack/backend/storybook profiles and mode-aware plugin planning (commit 324f50a)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/.devctl.yaml — Shared devctl profiles
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/DEVCTL.md — Profile runbook
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/scripts/devctl-plugin.py — Mode-aware devctl plugin


## 2026-05-14

Step 18: Full-stack smoke test showed print-mode process output was not projected; added process-output message upserts, tracing logs, and preset default unwrapping (commit 5bf2314).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/projector.go — Process output projection
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/types/presets.ts — Preset default unwrapping


## 2026-05-14

Step 19: Made RPC mode the default dashboard run mode and tightened RPC frame mapping after real preset smoke validation (commit e8eaf91).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/frame_mapper.go — RPC frame mapping
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/runtime/runtime.go — RPC default


## 2026-05-14

Step 20: Hardened preset prompts with a mandatory output schema contract that allows scratch tables but forbids modifying required result tables (commit 8c9f448).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/preview.go — Prompt contract generation
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/presets/preview_test.go — Prompt contract tests


## 2026-05-14

Step 21: Fixed devctl plugin deadline fallback so Docker builds no longer time out after one second; validated devctl up (commit 07272b6).

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/scripts/devctl-plugin.py — Deadline fallback fix

