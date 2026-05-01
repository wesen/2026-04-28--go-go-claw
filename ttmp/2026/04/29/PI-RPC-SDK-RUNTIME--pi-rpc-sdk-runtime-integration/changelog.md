# Changelog

## 2026-04-29

- Initial workspace created


## 2026-04-29

Created the PI-RPC-SDK-RUNTIME ticket, researched pi RPC/SDK docs and examples, wrote the intern-facing design/implementation guide, and created the work diary.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/design-doc/01-pi-rpc-sdk-runtime-integration-design-and-implementation-guide.md — Main design guide
- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/reference/01-diary.md — Work diary


## 2026-04-29

Validated frontmatter for the design guide and diary, dry-ran the reMarkable upload, uploaded the design PDF to /ai/2026/04/29/PI-RPC-SDK-RUNTIME, and verified it appears in the remote listing.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/design-doc/01-pi-rpc-sdk-runtime-integration-design-and-implementation-guide.md — Validated and uploaded to reMarkable


## 2026-04-29

Updated the diary with validation and reMarkable upload details after successful upload verification.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/ttmp/2026/04/29/PI-RPC-SDK-RUNTIME--pi-rpc-sdk-runtime-integration/reference/01-diary.md — Diary now records validation and upload details


## 2026-04-29

Implemented first RPC runtime primitives: added internal/pi JSONL frame parsing, command writing, RPC subprocess client scaffolding, tests for response/event/malformed/large-frame handling, and added rpc_events persistence helpers in the SQLite store.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/pi/jsonl.go — pi RPC JSONL frame parser and command writer
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/pi/jsonl_test.go — fake parser tests for RPC frames
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/pi/rpc_client.go — subprocess client scaffold for pi --mode rpc
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/store/store.go — rpc_events schema and persistence helpers
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/store/store_test.go — rpc_events round-trip test


## 2026-05-01

Wired an opt-in pi_mode=rpc run path through the runtime and CLI, added an API endpoint for raw RPC events, fixed Docker RPC stdin with -i, and validated a real Dockerized pi --mode rpc smoke run that persisted raw RPC events and final messages.

### Related Files

- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/api/server.go — Raw RPC events API endpoint
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/commands/root.go — Glazed --pi-mode flag
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/rpc_mapping.go — Minimal RPC event-to-message mapping helpers
- /home/manuel/code/wesen/2026-04-28--go-go-claw/internal/runtime/runtime.go — Opt-in RPC execution path and Docker RPC command construction

