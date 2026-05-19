# Changelog

## 2026-05-13

- Initial workspace created


## 2026-05-13

Created implementation guide and diary for GEC-style dashboard WebSocket protobuf transport migration

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/design/01-dashboard-websocket-protobuf-transport-implementation-guide.md — Guide for generated sessionstream ServerFrame/ClientFrame and dashboard Any payload decoding
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/reference/01-diary.md — Diary for the guide creation step


## 2026-05-13

Recorded guide creation commit 2f4137fc9700a8a98716743ae9d61ac05153c9ae in the diary

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/reference/01-diary.md — Step 1 now points to the committed guide documentation


## 2026-05-14

Implemented hard dashboard WebSocket protobuf cutover with generated TS bindings, backend protobuf oneof adapter, frontend Any decoding, and tests (commits f41967a, fd31046, 74419f0)

### Related Files

- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/ws_proto.go — Dashboard-local protobuf JSON sessionstream WebSocket adapter
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/ws/protobuf.ts — Frontend generated ServerFrame/ClientFrame codec boundary
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/ws/snapshotMapping.ts — Generated snapshot Any payload to store entity mapper
- /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/ws/uiEventMapping.ts — Generated Any payload to store entity mapper

