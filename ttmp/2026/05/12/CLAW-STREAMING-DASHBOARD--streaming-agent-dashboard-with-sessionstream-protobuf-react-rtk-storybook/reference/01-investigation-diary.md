---
Title: ""
Ticket: ""
Status: ""
Topics: []
DocType: ""
Intent: ""
Owners: []
RelatedFiles:
    - Path: .devctl.yaml
      Note: devctl profiles (commit 324f50a)
    - Path: internal/api/dashboard.go
      Note: Dashboard HTTP handlers added in Phase 7 (commit 1b96a7b6cd3c9f5068ebd919c0689283fd7c81a2)
    - Path: internal/api/dashboard_ws_test.go
      Note: WebSocket integration test (commit d71cf87)
    - Path: internal/api/server.go
      Note: Dashboard route mounting added in Phase 7 (commit 1b96a7b6cd3c9f5068ebd919c0689283fd7c81a2)
    - Path: internal/commands/root.go
      Note: |-
        Serve command initializes dashboard service (commit 1b96a7b6cd3c9f5068ebd919c0689283fd7c81a2)
        Glazed serve command flags and dashboard DB/DSN wiring (commit a09e8265ee38b16de9a000dd9f9eae4c20640a5b)
    - Path: internal/dashboard/commands.go
      Note: Normalizes empty dashboard start commands to the default rpc mode (commit e8eaf91)
    - Path: internal/dashboard/frame_mapper.go
      Note: Maps pi RPC message/tool frames with stable IDs and accumulated partials (commit e8eaf91)
    - Path: internal/dashboard/frame_mapper_test.go
      Note: Tests RPC message identity
    - Path: internal/dashboard/observer.go
      Note: Adds runtime observer trace logs for smoke debugging (commit 5bf2314)
    - Path: internal/dashboard/projector.go
      Note: Projects ClawProcessOutput into per-source message upserts (commit 5bf2314)
    - Path: internal/dashboard/ws_proto.go
      Note: Adds WebSocket subscribe/publish trace logs (commit 5bf2314)
    - Path: internal/presets/preview.go
      Note: Appends mandatory output schema contract to rendered preset prompts (commit 8c9f448)
    - Path: internal/presets/preview_test.go
      Note: Verifies prompt hardening contract text and schema details (commit 8c9f448)
    - Path: internal/runtime/runtime.go
      Note: Defines rpc as the default pi execution mode (commit e8eaf91)
    - Path: scripts/devctl-plugin.py
      Note: |-
        devctl profile-aware plugin (commit 324f50a)
        Avoids collapsing stale devctl deadlines into one-second build subprocess timeouts (commit 07272b6)
    - Path: ttmp/2026/05/12/CLAW-STREAMING-DASHBOARD--streaming-agent-dashboard-with-sessionstream-protobuf-react-rtk-storybook/design/02-frontend-designer-handoff.md
      Note: Frontend handoff written after backend route/serve completion
    - Path: web/src/app/macos1-bridge.css
      Note: macOS1 theme bridge (commit c14d116)
    - Path: web/src/components/organisms/DashboardShell/DashboardShell.tsx
      Note: Main layout organism (commit f890e78)
    - Path: web/src/services/dashboardApi.ts
      Note: RTK Query API slice (commit f890e78)
    - Path: web/src/types/presets.ts
      Note: Unwraps generated protobuf Value defaults for preset forms (commit 5bf2314)
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---










# Diary

## Goal

Chronological record of the investigation and design process for the streaming agent dashboard ticket (CLAW-STREAMING-DASHBOARD).

## Step 1: Codebase Survey and Architecture Mapping

This step maps the existing architecture of the go-go-claw project, the sessionstream framework, the pinocchio chatapp reference, the GEC-RAG coinvault reference, and the os-core/os-chat frontend packages. The goal is to produce an evidence-backed understanding of how each component works and how they fit together before designing the claw dashboard.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr ticket to add a streaming agent dashboard to ./2026-04-28--go-go-claw/. We plan to use ./sessionstream/ (see an example in ./pinocchio/cmd/web-chat/ and its chatapp framework), with another example at /home/manuel/code/gec/2026-03-16--gec-rag. Analyze the situation, what the agent can emit in terms of streaming and how, the documentation that is relevant, if you need more documentation about a subject, and analyze also using protobuf for comm, a react / rtk-query / storybook based setup. Create a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet points and pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and then upload to remarkable. We also plan to use /home/manuel/code/wesen/go-go-golems/go-go-os-frontend os-core as a framework for UI (see package on npm : https://www.npmjs.com/package/@go-go-golems/os-core)"

**Assistant interpretation:** Create a comprehensive intern-facing design doc for adding a streaming agent dashboard to go-go-claw, using sessionstream as the backend substrate, protobuf for typed events, and os-core + RTK Query + Storybook for the frontend.

**Inferred user intent:** Produce a production-ready design that an intern can follow to implement a real-time streaming dashboard, with enough context that they don't need to reverse-engineer the existing codebases.

### What I did

- Read all core sessionstream Go packages: hub.go, types.go, schema.go, bus.go, handler.go, consumer.go, projection.go, fanout.go, hydration.go, ws/server.go.
- Read the pinocchio cmd/web-chat implementation: main.go, app/server.go, projections.go, chat.proto.
- Read the go-go-claw internals: runtime.go, rpc_mapping.go, rpc_client.go, jsonl.go, rpc_types.go, store.go, api/server.go.
- Read the GEC-RAG coinvault proto and sessionstream handlers.
- Read os-core package.json, index.ts, parts.ts, types.ts, and the desktop/features directory structure.
- Read os-chat's conversation manager, ws manager, and timeline slice.
- Read the docmgr, diary, remarkable-upload, and ticket-research skill files.

### Why

Need a complete understanding of all five layers (pi RPC, claw runtime, sessionstream, protobuf, React/os-core) before writing the design.

### What worked

- The sessionstream codebase is clean, well-documented, and the types are small enough to read in full.
- The pinocchio web-chat is an excellent reference: it demonstrates the exact wiring pattern (schema registration → hub → projections → WebSocket → timeline slice).
- The GEC-RAG coinvault shows how to add domain-specific protobuf entities beyond chat messages.

### What didn't work

- The os-core npm page (https://www.npmjs.com/package/@go-go-golems/os-core) is private/empty on the public registry — it's published to the GitHub npm registry. I had to read the local source instead.

### What I learned

- The pi RPC frame taxonomy is richer than the current claw mapping preserves. `message_update` carries structured content blocks (text, thinking, toolCall), but claw's current `handleRPCFrame` collapses everything to debug events.
- The sessionstream WebSocket transport is already a `UIFanout`, so no custom fanout code is needed.
- os-chat's `WsManager` and `ConversationManager` are reusable patterns that just need URL and event-name adaptation.
- The `timelineSlice` from os-chat is the exact Redux pattern needed: `upsertEntity` with version-aware merge.

### What was tricky to build

- Determining the right granularity for the protobuf schema. Too fine (one event per pi content block type) vs. too coarse (a single `PiFrameEvent`). I chose a middle ground: explicit events for the most important frame types (`message_update` → `ClawAgentTextDelta`, `tool_execution_start` → `ClawToolExecutionStarted`) and a `ClawRawFrameEvent` catch-all for everything else.
- Mapping the `message_update` content blocks, which can be a plain string or an array of typed blocks. The RPC bridge must parse both formats.

### What warrants a second pair of eyes

- The protobuf schema's field naming and numbering — once generated code is in use, changes are breaking.
- The RPC bridge's frame dispatch logic — especially the `message_update` content block parsing.
- The projection accumulation logic for text deltas — must read current entity from `TimelineView` and append, not overwrite.

### What should be done in the future

- Add explicit protobuf types for `compaction_start`/`compaction_end` if the dashboard needs to show compaction progress.
- Consider a JavaScript SEM reducer runtime for runtime projection customization.
- Consider the Watermill Redis bus path for multi-instance deployments.
- Add auth/authorization once the dashboard is used beyond local labs.

### Code review instructions

- Start with the design doc at `ttmp/.../design/01-streaming-agent-dashboard-architecture-and-implementation-guide.md`.
- Verify that the protobuf schema (section 5.3) covers all pi RPC frame types.
- Verify that the projection pseudocode (section 5.5) correctly handles the `TimelineView` read-modify-write pattern.
- Cross-reference the pi RPC frame types with `internal/pi/rpc_types.go` and `internal/runtime/rpc_mapping.go`.

### Technical details

- docmgr ticket: CLAW-STREAMING-DASHBOARD
- Design doc path: `ttmp/2026/05/12/CLAW-STREAMING-DASHBOARD--.../design/01-streaming-agent-dashboard-architecture-and-implementation-guide.md`
- Key Go packages examined: `sessionstream/pkg/sessionstream/*.go`, `pinocchio/cmd/web-chat/app/server.go`, `pinocchio/pkg/chatapp/projections.go`
- Key TS files examined: `pinocchio/cmd/web-chat/web/src/ws/protocol.ts`, `pinocchio/cmd/web-chat/web/src/store/timelineSlice.ts`, `os-chat/src/chat/runtime/conversationManager.ts`, `os-chat/src/chat/ws/wsManager.ts`

## Step 2: V2 Architecture Review and Big-Brother Corrections

This step reviewed the first design document against a second independent draft and converted the useful differences into V2 architecture decisions. The goal was to reduce implementation risk before interns start coding, especially around session identity, projection consistency, protobuf message shape, and reconnect semantics.

### Prompt Context

**User prompt (verbatim):** "Your little brothers were bothd oing a design. It's time for you the big brother to step in, and assess the design they are about to implement / how to improve it / what was good. 

Assess, then update the document and upload to remarkable as v2"

**Assistant interpretation:** Act as a senior reviewer, assess both draft designs, preserve what is good, correct weak spots, update the primary design document, and deliver a v2 PDF to reMarkable.

**Inferred user intent:** Prevent the team from implementing a merely plausible design when a few architectural corrections can make the implementation clearer, safer, and easier to test.

### What I did

- Added a new V2 assessment section to the design doc explaining what was good, what changes, and why.
- Updated the protobuf design to include:
  - `run_id == session_id` as an invariant.
  - `pi_mode` and `GetRunStateCommand`.
  - separate run lifecycle (`ClawRunCreated`, `ClawRunStatusChanged`) and agent lifecycle (`ClawAgentStarted`, `ClawAgentEnded`) events.
  - entity-wrapper UI events (`ClawRunUpsert`, `ClawMessageUpsert`, etc.).
  - `ClawProcessOutput` and `ClawRawFrameEntity`/`ClawRawFrameUpsert` for debug and protocol-evolution safety.
- Replaced the old flattened UI event model with entity-wrapper live upserts.
- Added a shared pure projector pattern so UI and timeline projections cannot drift.
- Updated the frame mapping table with lifecycle, raw-frame, coalescing, and dashboard-session notes.
- Added open questions for reconnect replay depth, WebSocket command ingress, and os-chat import-vs-adapt strategy.

### Why

The first design had strong domain modeling but overcomplicated UI events with flattened deltas. The second design had simpler entity-wrapper UI events and better open questions. V2 keeps the stronger domain model while adopting the simpler and safer reducer contract.

### What worked

- The entity-wrapper UI event approach makes snapshots and live updates share the same frontend reducer path.
- The shared projector pattern resolves a subtle sessionstream issue: both UI and timeline projections are computed before the store applies timeline changes.
- The hybrid session model clarifies how the dashboard sidebar updates without subscribing to every run.

### What didn't work

- The original V1 design still had stale references to flattened UI event names (`ClawTextDeltaUpdate`, `ClawToolStatusUpdate`) after the schema change. I searched and removed those stale references.

### What I learned

- It is not enough to say "UI projection wraps entities"; because of sessionstream's ordering, the implementation must explicitly share projection logic.
- Reconnect semantics must be stated precisely. The current WebSocket adapter snapshots state but does not replay missed UI deltas.

### What was tricky to build

The trickiest part was choosing where accumulation lives. V2 assigns accumulation to the backend projector/bridge, not the frontend reducer. The frontend reducer should upsert complete entity payloads; it should not concatenate token deltas itself. This makes reconnect snapshots, live UI updates, and Storybook examples all use the same entity shape.

### What warrants a second pair of eyes

- The protobuf field numbering in the revised schema.
- Whether to include `ClawRawFrameEntity` in default timeline snapshots or gate it behind debug mode.
- The hybrid dashboard-session + run-session model, especially how `ClawRunListChanged` is populated.

### What should be done in the future

- Decide if strict replay is required beyond snapshot hydration.
- Decide if WebSocket command ingress should be designed after V1.
- Evaluate whether os-chat is stable enough to import directly.

### Code review instructions

- Start with section 1.1 of the design document for V2 decisions.
- Then review sections 5.3, 5.4, and 5.5 together; they now define the implementation contract.
- Validate that implementation uses constants for all schema names and that projection tests assert UI/timeline parity.

### Technical details

- Updated design doc: `design/01-streaming-agent-dashboard-architecture-and-implementation-guide.md`
- V2 upload name: `CLAW-STREAMING-DASHBOARD Streaming Agent Dashboard Design v2`

## Step 3: Backend-Only Task Plan and Implementation Start

This step narrows the ticket from full-stack design to a backend-only implementation plan. Frontend work remains documented in the architecture guide, but the actionable ticket tasks now focus on protobuf generation, sessionstream schema registration, projection logic, RPC frame mapping, runtime hooks, dashboard service wiring, HTTP/WebSocket routes, and CLI/server integration.

### Prompt Context

**User prompt (verbatim):** "ok, Add detailed tasks split in phases to the ticket for all the backend work. We'll do frontend later. 

Then work on them, task by task, keep a diary as you work (see skill), commit at appropriate intervals"

**Assistant interpretation:** Replace broad mixed frontend/backend tasks with a backend-only phased task breakdown, then start implementing those tasks incrementally with diary updates and focused commits.

**Inferred user intent:** Move from architecture into implementation while preserving auditability: each phase should be clear, testable, and committable.

### What I did

- Inspected the git state before editing.
- Read the git commit workflow instructions.
- Replaced `tasks.md` with backend-only phases 0 through 8.
- Deferred all frontend tasks into a separate deferred section.

### Why

The existing task list still included React, Storybook, and os-core work. The user explicitly wants backend work first, so the ticket needed a task plan that an implementer can execute without jumping across frontend concerns.

### What worked

- The current repo already has a clean backend entrypoint (`internal/api`, `internal/runtime`, `internal/pi`, `internal/store`) that maps well to the backend phases.
- `buf` and `protoc` are installed locally, so Phase 1 protobuf generation is feasible in this environment.

### What didn't work

- N/A so far.

### What I learned

- The parent workspace has a `go.work` including `./sessionstream`, which should make local sessionstream development possible, but `go.mod` still needs a proper `require` entry once imports are added.

### What was tricky to build

The task split needed to preserve legacy behavior while adding sessionstream. The key decision is to dual-write in the runtime observer phase rather than rewrite the runtime and store all at once.

### What warrants a second pair of eyes

- Whether Phase 5 observer hooks should live in `internal/runtime` or be entirely hidden behind `internal/dashboard` wrappers.
- Whether Phase 6 should use the sessionstream SQLite hydration store or an in-memory store by default for first server integration.

### What should be done in the future

- After backend Phase 8, re-open frontend tasks as a new implementation pass.

### Code review instructions

- Review `tasks.md` first to understand the implementation order.
- Ensure commits are phase-sized and do not mix frontend work into backend phases.

### Technical details

- Ticket task file: `tasks.md`
- Current branch: `task/pi-agent-dashboard`

## Step 4: Phase 1 Protobuf Schema and Go Generation

This step implemented Phase 1 of the backend plan: the protobuf contract and Go code generation. The schema now exists in the repository and generated Go types compile with the existing backend.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue backend implementation task-by-task, keeping the diary and committing appropriate milestones.

**Inferred user intent:** Land small, validated backend foundations before wiring sessionstream behavior.

### What I did

- Created `proto/claw/dashboard/v1/dashboard.proto`.
- Added backend command messages: `StartRunCommand`, `StopRunCommand`, `AbortRunCommand`, `GetRunStateCommand`.
- Added typed backend events for run lifecycle, agent lifecycle, text, thinking, tool execution, turns, bash execution, process output, and raw frame fallback.
- Added timeline entity messages and entity-wrapper UI events.
- Added `buf.yaml` and `buf.gen.yaml` for Go protobuf generation.
- Ran `buf lint` and fixed the package-directory lint mismatch by excepting `PACKAGE_DIRECTORY_MATCH`, matching the repo's `proto/...` layout.
- Ran `buf generate` and generated `internal/pb/proto/claw/dashboard/v1/dashboard.pb.go`.
- Ran `go test ./...` successfully.
- Marked Phase 0 and Phase 1 tasks complete.

### Why

The rest of the backend work depends on concrete `proto.Message` types. sessionstream validates payload types against registered protobuf prototypes, so schema generation has to land before schema registration and projection code.

### What worked

- `buf` and the remote Go plugin were available locally.
- Generated code compiled without changing existing application code.
- `go test ./...` passed after generation.

### What didn't work

- First `buf lint` failed with:
  - `Files with package "claw.dashboard.v1" must be within a directory "claw/dashboard/v1" relative to root but were in directory "proto/claw/dashboard/v1".`
- I fixed this by adding `PACKAGE_DIRECTORY_MATCH` to the lint exceptions in `buf.yaml`, consistent with the repo's chosen `proto/...` source layout.

### What I learned

- The project can keep generated Go code under `internal/pb/proto/...` using `paths=source_relative`, which mirrors the pinocchio layout.

### What was tricky to build

Choosing the proto field numbers matters because changing them later becomes a compatibility concern. I kept the V2 design's ordering and explicitly included `pi_mode`, process output, raw frames, and entity-wrapper UI events up front.

### What warrants a second pair of eyes

- Protobuf field names and numbering before downstream code depends on them.
- Whether `ClawRawFrameEntity` should be included in all snapshots or only debug snapshots.

### What should be done in the future

- Phase 2 should add schema name constants and registry tests.
- Consider TypeScript generation later when frontend work starts.

### Code review instructions

- Review `proto/claw/dashboard/v1/dashboard.proto` first.
- Then inspect generated `internal/pb/proto/claw/dashboard/v1/dashboard.pb.go` only for package path sanity; do not hand-edit generated code.
- Re-run `buf lint && buf generate && go test ./...`.

### Technical details

Commands run:

- `buf lint` (failed first due to package directory match)
- `buf lint && buf generate && find internal/pb -type f -maxdepth 8 | sort && go test ./...` (passed)

## Step 5: Phase 2 Dashboard Schema Registration

This step implemented the backend dashboard package skeleton for schema names and registration. The code now has one canonical place for command/event/UI-event/entity names and one function that populates a `sessionstream.SchemaRegistry` with every generated protobuf payload type.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue backend implementation task-by-task with tests and commits at phase boundaries.

**Inferred user intent:** Build the sessionstream integration from typed, tested foundations rather than ad-hoc string literals.

### What I did

- Added `github.com/go-go-golems/sessionstream` as a Go dependency.
- Chose `sessionstream v0.0.3` instead of `v0.0.5` to reduce unrelated dependency churn; `v0.0.5` pulled in a newer direct `glazed` requirement.
- Created `internal/dashboard/names.go` with constants for:
  - dashboard session id,
  - command names,
  - backend event names,
  - UI event names,
  - timeline entity kinds.
- Created `internal/dashboard/schema.go` with `RegisterSchemas` and `NewSchemaRegistry`.
- Created `internal/dashboard/schema_test.go` covering:
  - all command schemas,
  - all event schemas,
  - all UI event schemas,
  - all timeline entity schemas,
  - nil registry rejection,
  - command JSON decode,
  - proto JSON marshal,
  - clone behavior from the schema registry.
- Ran `gofmt`.
- Ran `go test ./internal/dashboard ./...` successfully.
- Marked Phase 2 tasks complete.

### Why

The next phases depend on stable names and a populated schema registry. Centralizing names avoids brittle string literals in projectors, command handlers, and frame mappers.

### What worked

- The generated protobuf package imported cleanly from `internal/pb/proto/claw/dashboard/v1`.
- `sessionstream.SchemaRegistry` provided the needed command/event/UI/entity registration and protojson helpers.
- Tests verified JSON naming (`runId`, `inputDbPath`, `piMode`) through `DecodeCommandJSON`.

### What didn't work

- `go get github.com/go-go-golems/sessionstream@v0.0.5` initially caused broad dependency upgrades, including `glazed v1.2.7`. Since this repo already depends on `glazed v1.0.5`, I downgraded sessionstream to `v0.0.3`, which still contains the required APIs and avoids the direct glazed upgrade.
- Some transitive dependency updates remain because sessionstream requires them (`go-sqlite3 v1.14.42`, `goldmark v1.8.2`, Watermill, protobuf).

### What I learned

- Published sessionstream versions have different dependency shapes than the local workspace copy. Choosing the smallest compatible version keeps this phase focused.

### What was tricky to build

Avoiding dependency noise was the tricky part. The first `go get` was functionally correct but too broad for a focused phase commit, so I checked published sessionstream versions and selected v0.0.3.

### What warrants a second pair of eyes

- Whether depending on sessionstream v0.0.3 is acceptable or whether the project should intentionally absorb v0.0.5 and its newer glazed dependency later.
- Whether the constants should exactly match protobuf message names or use lower snake-case wire names; current design uses lower snake-case for commands and protobuf-style names for events/entities.

### What should be done in the future

- Phase 3 should implement the shared projector and parity tests using these constants.

### Code review instructions

- Review `internal/dashboard/names.go` first.
- Review `internal/dashboard/schema.go` second and confirm every proto message is registered once.
- Run `go test ./internal/dashboard ./...`.

### Technical details

Commands run:

- `go get github.com/go-go-golems/sessionstream@v0.0.5` (too much dependency churn)
- `go get github.com/go-go-golems/sessionstream@v0.0.3 ...` (reduced dependency churn)
- `go mod tidy`
- `gofmt -w internal/dashboard/names.go internal/dashboard/schema.go internal/dashboard/schema_test.go`
- `go test ./internal/dashboard ./...`

## Step 6: Phase 3 Shared Projector and Projection Adapters

This step implemented the shared projection layer. Backend dashboard events now map to both timeline entities and matching entity-wrapper UI events through a single pure helper, which is the core correctness invariant for the sessionstream integration.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue backend implementation task-by-task, testing and committing each phase.

**Inferred user intent:** Build the backend in small validated slices and record the implementation reasoning.

### What I did

- Created `internal/dashboard/projector.go`.
- Added `ProjectedUpsert` containing both a `sessionstream.TimelineEntity` and matching `sessionstream.UIEvent`.
- Implemented `ProjectClawEvent(ctx, ev, view, now)` for:
  - run creation,
  - run status changes,
  - agent start/end,
  - text delta and finish,
  - thinking delta and finish,
  - tool execution start/update/finish,
  - bash execution,
  - raw frame fallback.
- Added helpers that read current entities from `sessionstream.TimelineView` and clone protobuf payloads.
- Added wrapper helpers for entity-wrapper UI events.
- Added `internal/dashboard/projections.go` with thin `TimelineProjection` and `UIProjection` adapters.
- Added `internal/dashboard/projector_test.go` covering run lifecycle, text accumulation, accumulated-text override, thinking accumulation, tool lifecycle, bash execution, raw frame fallback, adapter behavior, unsupported payload errors, and UI/timeline parity.
- Ran `gofmt` and `go test ./internal/dashboard ./...` successfully.
- Marked Phase 3 tasks complete.

### Why

sessionstream computes UI and timeline projections before applying timeline entities to the store. If those projections implement their own logic separately, they can drift. A shared projector prevents this and makes tests easier.

### What worked

- The entity-wrapper UI event design made parity tests straightforward: each UI event payload contains the exact entity payload expected by the timeline store.
- Text and tool output accumulation can use either incremental chunks or authoritative accumulated fields from the bridge.

### What didn't work

- The first generic clone helper attempted to compare generic protobuf pointer values directly to `nil`, which Go rejected:
  - `invalid operation: payload == nil (mismatched types T and untyped nil)`
  - `invalid operation: msg == nil (mismatched types T and untyped nil)`
- I fixed this by using `any(payload) == nil` / `any(msg) == nil` in the generic helper.

### What I learned

- The generic protobuf helper is convenient but needs care because `T proto.Message` is an interface constraint and Go cannot assume direct nil comparability for all type arguments.

### What was tricky to build

The subtle part was preserving old entity fields while applying status/delta updates. The tests exercise this with existing run/message/tool entities in a fake `TimelineView`.

### What warrants a second pair of eyes

- Whether `ClawAgentStarted` should only update run status when the run is `starting`, as implemented, or always force `running`.
- Whether `ClawProcessOutput` should stay projection-free or create debug entities.
- Whether raw frame ids should use the current stable hash or include an ordinal later.

### What should be done in the future

- Phase 4 should map actual pi RPC frames into the typed events consumed by this projector.

### Code review instructions

- Start with `ProjectClawEvent` in `internal/dashboard/projector.go`.
- Then review `assertEntityAndUIParity` in `projector_test.go`; this is the key V2 invariant test.
- Run `go test ./internal/dashboard ./...`.

### Technical details

Commands run:

- `gofmt -w internal/dashboard/projector.go internal/dashboard/projections.go internal/dashboard/projector_test.go`
- `go test ./internal/dashboard ./...`

## Step 7: Phase 4 Pi RPC Frame Mapper

This step implemented the adapter from low-level `pirpc.Frame` JSONL records to typed dashboard sessionstream events. The frame mapper is the boundary between pi's evolving JSON protocol and the protobuf-backed dashboard domain.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue backend implementation with phase-sized commits and diary entries.

**Inferred user intent:** Build the streaming pipeline from pi RPC frames toward sessionstream events without yet wiring runtime/server lifecycle.

### What I did

- Created `internal/dashboard/frame_mapper.go`.
- Added `MapRPCFrame(runID, frame, opts)`.
- Added `FrameMapOptions` with `IncludeResponseFrames` for debug inclusion of command responses.
- Added explicit `DeltaCoalescer` interface and `ImmediateCoalescer` implementation as the coalescing seam.
- Mapped `agent_start` to `ClawAgentStarted`.
- Mapped `agent_end` to `ClawAgentEnded` and `ClawRunStatusChanged`.
- Mapped `message_start`, `message_update`, and `message_end`.
- Parsed message content as either a string or an array of content blocks.
- Extracted text blocks to `ClawAgentTextDelta`.
- Extracted thinking blocks to `ClawAgentThinkingDelta`.
- Extracted `bashExecution` role messages to `ClawBashExecution`.
- Mapped tool execution start/update/end frames to typed tool events.
- Mapped turn start/end to typed turn events.
- Mapped unknown frame types to `ClawRawFrameEvent`.
- Skipped `response` frames by default and included them as raw frames in debug mode.
- Added `frame_mapper_test.go` with representative raw JSON fixtures.
- Ran `gofmt` and `go test ./internal/dashboard ./internal/pi ./internal/runtime ./...` successfully.
- Marked Phase 4 tasks complete.

### Why

The runtime already receives pi frames, but those frames are too raw for the dashboard. This mapper gives the rest of the backend a typed event stream while preserving unknown frames for audit/debugging.

### What worked

- Existing `pirpc.Frame` already preserves `Raw`, which made it possible to add typed mapping without changing the low-level RPC client.
- The content-block parser covers text, thinking, and bash/tool-style blocks.
- The response-frame default avoids polluting the normal timeline with command acknowledgements.

### What didn't work

- No major failures. I initially expected to need a real batching accumulator, but for this phase an explicit `DeltaCoalescer` interface plus `ImmediateCoalescer` is enough to preserve the design seam without overbuilding.

### What I learned

- The mapper can stay independent of runtime/server wiring. That makes it easy to unit-test with raw JSON fixtures before subprocess integration.

### What was tricky to build

The tricky part is that pi frame JSON is not guaranteed to use one stable shape. The mapper checks top-level fields, nested `message`, optional nested `tool`, snake_case and camelCase keys, and falls back to raw frames when it cannot confidently interpret content.

### What warrants a second pair of eyes

- Whether `agent_end` should always imply `ClawRunStatusChanged(succeeded)` or whether status should be inferred from more detailed error fields.
- Whether tool-call content blocks should create `ClawToolExecutionStarted` or remain raw until real frame samples are collected.
- Whether response frames should be persisted in the legacy `rpc_events` table only, or also optionally in sessionstream raw debug entities.

### What should be done in the future

- Phase 5 should invoke this mapper from runtime observer hooks.
- Replace `ImmediateCoalescer` with a timed accumulator if tests show too many UI events for fast token streams.

### Code review instructions

- Review `MapRPCFrame` switch cases first.
- Review `extractMessageContent` for content-block parsing.
- Review `frame_mapper_test.go` fixtures and add real pi samples as they are observed.
- Run `go test ./internal/dashboard ./internal/pi ./internal/runtime ./...`.

### Technical details

Commands run:

- `gofmt -w internal/dashboard/frame_mapper.go internal/dashboard/frame_mapper_test.go`
- `go test ./internal/dashboard ./internal/pi ./internal/runtime ./...`

## Step 8: Phase 5 Runtime Observer Hooks

This step added observer hooks to the existing runtime while preserving the legacy SQLite write path. The runtime can now notify a dashboard adapter about run lifecycle changes, process output, and raw RPC frames without forcing the old REST/polling endpoints to change yet.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue backend implementation, preserving compatibility and committing phase-sized slices.

**Inferred user intent:** Add streaming integration points without breaking the current dashboard/API.

### What I did

- Added `internal/runtime/observer.go`.
- Added `Observer` interface with callbacks for:
  - `RunCreated`,
  - `RunStatusChanged`,
  - `ProcessOutput`,
  - `RPCFrame`.
- Added `ObserverHooks` adapter for tests and later dashboard integration.
- Added `Service.Observer` field and `WithObserver` setter.
- Added safe observer notification helpers that recover from observer panics.
- Called `notifyRunCreated` after the legacy run row is inserted.
- Called `notifyRunStatusChanged` for running, succeeded, failed, and cancelled transitions.
- Converted `streamLines` into a service method and notified process stdout/stderr while keeping `messages` table writes.
- Notified RPC stderr output through `ProcessOutput`.
- Notified every received `pirpc.Frame` before legacy `handleRPCFrame` processing.
- Added observer tests for hook dispatch, panic safety, and legacy message-store behavior during streamed process output.
- Ran `gofmt` and `go test ./internal/runtime ./internal/store ./...` successfully.
- Marked Phase 5 tasks complete.

### Why

The dashboard should not rewrite the runtime loop all at once. Observer hooks provide a compatibility seam: the old SQLite rows remain authoritative for current REST endpoints, while the dashboard can receive typed streaming signals in later phases.

### What worked

- The observer seam required only localized changes to runtime startup, status updates, process streaming, and RPC frame receive points.
- Legacy store writes were preserved; tests verify `streamLines` still writes `messages` rows.

### What didn't work

- The task wording included "cannot block indefinitely". The runtime cannot prevent an arbitrary observer implementation from blocking without adding goroutine queues and backpressure policy. For this phase, I made observer panics non-fatal and documented that implementations must return quickly. The dashboard observer should be designed to publish quickly or enqueue internally.

### What I learned

- The runtime's current direct `st.UpdateRun` calls are spread across print-mode and RPC paths. Future cleanup could wrap status updates in a helper to avoid missing observer notifications.

### What was tricky to build

The balance was preserving behavior while adding hooks. I avoided changing `StartRun` semantics and avoided removing any legacy `AddEvent`, `AddMessage`, or `AddRPCEvent` calls.

### What warrants a second pair of eyes

- Whether observer callbacks should be synchronous (current) or queued/asynchronous.
- Whether panic recovery should record an internal warning row instead of silently recovering.
- Whether all status transitions are covered, especially early returns in future runtime changes.

### What should be done in the future

- Phase 6 should implement a dashboard observer that maps runtime hooks to sessionstream events using the Phase 4 frame mapper.

### Code review instructions

- Review `internal/runtime/observer.go`.
- Review runtime changes around every `UpdateRun` and every RPC frame receive.
- Run `go test ./internal/runtime ./internal/store ./...`.

### Technical details

Commands run:

- `gofmt -w internal/runtime/runtime.go internal/runtime/observer.go internal/runtime/observer_test.go`
- `go test ./internal/runtime ./internal/store ./...`

## Step 9: Phase 6 Dashboard Service, Hub Wiring, and Command Handlers

This step implemented the backend dashboard service that owns the sessionstream Hub, schema registry, hydration store, WebSocket fanout, runtime observer bridge, and command handlers. It is the first phase where the previously independent pieces are wired together.

### Prompt Context

**User prompt (verbatim):** "next phase is still go? if yes, then work on phase 6"

**Assistant interpretation:** Confirm Phase 6 is backend Go work and implement it now, with tests, task updates, diary, and commit.

**Inferred user intent:** Continue executing the backend plan without switching to frontend work.

### What I did

- Added `internal/dashboard/service.go`.
- Added `Service` owning:
  - runtime service,
  - schema registry,
  - hydration store,
  - WebSocket transport,
  - sessionstream Hub,
  - runtime observer bridge.
- Added service options:
  - `WithRuntime`,
  - `WithHydrationStore`,
  - `WithSQLiteDSN`,
  - `WithSQLitePath`.
- Added default in-memory sessionstream SQLite hydration store for tests/dev.
- Registered UI and timeline projections on the Hub.
- Added `Snapshot`, `WebSocketHandler`, `Hub`, and `Close` methods.
- Added `internal/dashboard/commands.go`.
- Implemented `start_run` command handler with `run_id == SessionId` enforcement.
- Added explicit unsupported command handlers for `stop_run`, `abort_run`, and `get_run_state` until runtime supports real cancellation/state APIs.
- Added `SubmitStartRun` helper for later HTTP API integration.
- Added `internal/dashboard/observer.go` runtime observer bridge.
- Observer bridge registers per-run publishers, publishes run lifecycle events to both the run session and dashboard aggregate session, maps RPC frames through the Phase 4 mapper, and publishes process output events.
- Added optional `RunID` to `runtime.StartRequest` so the dashboard API can enforce `run_id == sessionstream.SessionId` without maintaining an external mapping.
- Added `internal/dashboard/service_test.go` covering service construction, snapshot availability, start-run mismatch rejection, observer publication to run/dashboard sessions, RPC frame mapping through observer, and unsupported control command errors.
- Ran `gofmt` and `go test ./internal/dashboard ./...` successfully.
- Marked Phase 6 tasks complete.

### Why

The previous phases created isolated pieces. Phase 6 turns them into a backend service that later HTTP routes can mount. The runtime observer bridge is the key connection: runtime remains legacy-compatible, while sessionstream receives typed streaming events.

### What worked

- sessionstream's in-memory SQLite hydration store made service tests straightforward.
- Capturing the command payload in the runtime observer registration lets `RunCreated` publish prompt and request metadata even though legacy `store.Run` does not contain prompt.
- Publishing run lifecycle events to both the run session and dashboard session implements the hybrid session model from V2.

### What didn't work

- Real stop/abort/get-state commands cannot be implemented honestly yet because the current runtime does not retain a run registry or expose cancellation/state handles after `StartRun`. I wired explicit not-supported command handlers instead of pretending they work.

### What I learned

- `runtime.StartRun` needed an optional `RunID` field. Without it, the runtime generated its own id and the dashboard could not enforce `run_id == sessionstream.SessionId` cleanly.

### What was tricky to build

The tricky part was asynchronous publication. `start_run` receives a sessionstream `EventPublisher` during command handling, but runtime events arrive later from goroutines. The observer stores the publisher per run id and uses it when runtime callbacks fire.

### What warrants a second pair of eyes

- Whether storing `EventPublisher` per run is the right long-lived publication model, or whether dashboard service should expose a dedicated publisher interface.
- Whether dashboard aggregate session should receive full run lifecycle backend events (current) or a separate explicit `ClawRunListChanged` backend event in a future schema revision.
- Whether service default should be in-memory hydration or require explicit SQLite path in production CLI wiring.

### What should be done in the future

- Phase 7 should expose HTTP endpoints and WebSocket route using this service.
- Real stop/abort/get-state requires runtime process registry/cancellation handles.

### Code review instructions

- Start with `internal/dashboard/service.go` to understand ownership and lifecycle.
- Review `internal/dashboard/commands.go` for command semantics and run/session id enforcement.
- Review `internal/dashboard/observer.go` for async runtime-to-sessionstream publication.
- Run `go test ./internal/dashboard ./...`.

### Technical details

Commands run:

- `gofmt -w internal/dashboard/service.go internal/dashboard/observer.go internal/dashboard/commands.go internal/dashboard/service_test.go internal/runtime/runtime.go`
- `go test ./internal/dashboard ./...`

## Step 10: HTTP/WebSocket API Integration

This step mounted the server-side dashboard substrate behind HTTP endpoints. The main goal was to make the Phase 6 `dashboard.Service` reachable from the existing API server without removing or changing the legacy `/v1/runs` polling endpoints.

It also performed the first production-style CLI wiring: the `serve` command now creates a dashboard service with a persistent sessionstream SQLite hydration database under the runs directory, then passes it into the API server as an optional dependency.

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** Continue the backend implementation from the compacted session state, starting with Phase 7 HTTP/WebSocket API integration.

**Inferred user intent:** Keep advancing the `CLAW-STREAMING-DASHBOARD` backend implementation task-by-task, preserving tests, documentation, and focused commits.

**Commit (code):** 1b96a7b6cd3c9f5068ebd919c0689283fd7c81a2 — "Mount dashboard API routes"

### What I did

- Modified `internal/api/server.go` to add optional `api.WithDashboard(*dashboard.Service)` server configuration.
- Mounted new dashboard routes:
  - `POST /api/dashboard/sessions`
  - `GET /api/dashboard/sessions/{id}`
  - `POST /api/dashboard/sessions/{id}/stop`
  - `POST /api/dashboard/sessions/{id}/abort`
  - `GET /api/dashboard/ws`
- Added `internal/api/dashboard.go` with request/response structs, start-run command submission, snapshot encoding, explicit stop/abort handling, and WebSocket delegation.
- Added protobuf-aware snapshot JSON encoding using `protojson` so timeline entity payloads are emitted as normal JSON maps.
- Added `SubmitStopRun`, `SubmitAbortRun`, and `SubmitGetRunState` helpers to `internal/dashboard/commands.go` so API handlers can go through the registered Hub command path.
- Modified `internal/commands/root.go` so `claw-agent serve` creates a dashboard service with `dashboard.WithRuntime(rt)` and `dashboard.WithSQLitePath(filepath.Join(runsDir, "dashboard-sessionstream.db"))`.
- Added `internal/api/dashboard_test.go` covering service-unavailable behavior when dashboard is not configured, empty snapshot responses, explicit unsupported control errors, and legacy `/healthz` compatibility.
- Ran `gofmt`.
- Ran `go test ./internal/api ./internal/dashboard ./internal/commands`.
- Ran `go test ./...`.
- Committed the code as `1b96a7b6cd3c9f5068ebd919c0689283fd7c81a2`.
- Marked Phase 7 complete and updated Phase 8 partial progress.

### Why

The dashboard backend needed a stable HTTP boundary before frontend work can begin. Mounting routes behind an optional dashboard service lets tests and legacy callers continue constructing `api.New(rt)` while production `serve` can opt into the streaming substrate.

Using the Hub command path for stop/abort, even while unsupported, keeps API behavior aligned with the sessionstream command registry. The browser receives a clear `501 Not Implemented` instead of a misleading accepted response.

### What worked

- The optional `WithDashboard` server option kept legacy API construction backward-compatible.
- Empty session snapshots work through the sessionstream hydration store and produce a clean JSON response with `status: "idle"`.
- The existing explicit unsupported command handlers in `internal/dashboard` mapped naturally to HTTP `501` responses for stop/abort.
- `go test ./...` passed after the API and CLI wiring changes.

### What didn't work

- First validation failed because the checked-out workspace uses the local `./sessionstream` module through `go.work`, not the module-cache `sessionstream@v0.0.3` shape I initially inspected. The local `sessionstream.Snapshot` type has fields `SessionId`, `Ordinal`, and `Entities`, and `TimelineEntity` does not expose per-entity ordinal fields.

Exact failure:

```text
# github.com/go-go-golems/claw-agent-runtime/internal/api
internal/api/dashboard.go:148:43: snap.SnapshotOrdinal undefined (type sessionstream.Snapshot has no field or method SnapshotOrdinal)
internal/api/dashboard.go:155:47: entity.CreatedOrdinal undefined (type sessionstream.TimelineEntity has no field or method CreatedOrdinal)
internal/api/dashboard.go:156:47: entity.LastEventOrdinal undefined (type sessionstream.TimelineEntity has no field or method LastEventOrdinal)
FAIL	github.com/go-go-golems/claw-agent-runtime/internal/api [build failed]
ok  	github.com/go-go-golems/claw-agent-runtime/internal/dashboard	0.006s
FAIL	github.com/go-go-golems/claw-agent-runtime/internal/commands [build failed]
FAIL
```

I fixed this by encoding `snap.Ordinal` as `snapshotOrdinal` and emitting `"0"` for per-entity ordinal fields until/unless the local sessionstream entity type grows those fields.

### What I learned

- The `go.work` workspace can make the effective dependency shape differ from the module cache. For implementation work, local workspace modules are the source of truth.
- The API server can stay backward-compatible by making dashboard support an option instead of changing the `api.New(rt)` call shape in a breaking way.
- Explicit unsupported control commands are still useful once exposed over HTTP because they document the current runtime boundary in a way the frontend can handle.

### What was tricky to build

The tricky part was choosing the API/server ownership boundary. If `api.New` always created its own dashboard service, tests and callers would lose lifecycle control over the hydration store and runtime observer wiring. If the dashboard service were global, cleanup would be unclear. The chosen option-based design lets the CLI own construction and closing while the API server only owns route dispatch.

The second tricky part was snapshot JSON encoding. Timeline entities contain protobuf messages behind `proto.Message`; ordinary `encoding/json` cannot produce the intended protobuf JSON shape from that interface. The handler now uses `protojson` per entity payload, then converts to a normal `map[string]any` for response bodies.

### What warrants a second pair of eyes

- Whether the snapshot response should expose per-entity ordinal fields while the current local `sessionstream.TimelineEntity` does not carry them. The API currently emits `"0"` placeholders for response-shape compatibility.
- Whether `POST /api/dashboard/sessions` should require non-empty prompt/input DB fields or intentionally preserve runtime-level validation semantics.
- Whether dashboard hydration DB path should be configurable now, rather than defaulting to `<runs-dir>/dashboard-sessionstream.db`.
- Whether HTTP status mapping should distinguish runtime start validation errors from command dispatch errors more precisely than the current `400` for start failures.

### What should be done in the future

- Phase 8 should decide whether to add explicit `--dashboard-db` or `--dashboard-dsn` flags.
- Add a local smoke test that starts `claw-agent serve`, checks `/healthz`, checks an empty dashboard snapshot, and verifies `/api/dashboard/ws` upgrades.
- Add real stop/abort/get-state support only after runtime owns live run handles/cancellation.

### Code review instructions

- Start with `internal/api/server.go` to verify route mounting and optional dashboard ownership.
- Review `internal/api/dashboard.go` for request validation, Hub command submission, snapshot encoding, and HTTP status mapping.
- Review `internal/commands/root.go` for production service construction and dashboard hydration DB path.
- Review `internal/api/dashboard_test.go` for new endpoint and legacy compatibility coverage.
- Validate with `go test ./internal/api ./internal/dashboard ./internal/commands` and `go test ./...`.

### Technical details

Commands run:

- `gofmt -w internal/api/server.go internal/api/dashboard.go internal/api/dashboard_test.go internal/commands/root.go internal/dashboard/commands.go`
- `go test ./internal/api ./internal/dashboard ./internal/commands`
- `go test ./...`

## Step 11: Glazed Serve Flags and Frontend Handoff

This step finished the server-side operational polish needed before handing the project to frontend implementation. The serve command now uses the Glazed command framework for its flags, including explicit dashboard persistence controls, and the ticket now contains a frontend designer handoff with the API, WebSocket, entity, and Storybook contracts.

It also validated the server as an actual process rather than only through unit tests: the smoke test started `claw-agent serve`, hit `/healthz`, fetched an empty dashboard snapshot, and verified that the WebSocket transport sends `hello`, `snapshot`, and `subscribed` frames for a subscription.

### Prompt Context

**User prompt (verbatim):** "Add them, use the glazed framework for the flags. Then write a handoiff document to the frontend designer who is going to implement the web side of things, store in ticket."

**Assistant interpretation:** Add the remaining dashboard operational serve flags using Glazed command definitions, then write a ticket-stored frontend handoff document for the web implementer.

**Inferred user intent:** Close out the backend/operational handoff phase so the next person can confidently implement the React dashboard against a documented API and entity contract.

**Commit (code):** a09e8265ee38b16de9a000dd9f9eae4c20640a5b — "Add dashboard serve flags"

### What I did

- Converted `serve` from a hand-written Cobra command into a Glazed command:
  - added `ServeCommand`,
  - added `ServeSettings`,
  - added `NewServeCommand`,
  - implemented `RunIntoGlazeProcessor`.
- Added Glazed-backed flags:
  - `--addr`,
  - `--runs-dir`,
  - `--output-db`,
  - `--dashboard-db`,
  - `--dashboard-dsn`,
  - `--disable-dashboard`.
- Preserved dashboard defaults:
  - dashboard enabled by default,
  - dashboard hydration DB defaults to `<runs-dir>/dashboard-sessionstream.db`,
  - `--dashboard-dsn` overrides `--dashboard-db`.
- Added directory creation for explicit dashboard DB paths.
- Ran `gofmt`.
- Ran `go test ./internal/commands ./...`.
- Verified `go run ./cmd/claw-agent serve --help` includes the new dashboard flags.
- Ran a local server smoke test against a temporary runs directory and dashboard DB.
- Created `design/02-frontend-designer-handoff.md` in the ticket.
- Updated tasks and changelog.

### Why

The backend was technically mounted, but the operator still needed control over where dashboard sessionstream state is stored and whether the dashboard routes are enabled. Moving `serve` to Glazed keeps the command consistent with the rest of the CLI and makes the new flags discoverable through the standard generated help.

The frontend handoff is needed because the web implementation should not reverse-engineer WebSocket frames, entity wrappers, snapshot semantics, stop/abort limitations, or Storybook scenarios from Go code.

### What worked

- The existing Glazed command pattern used by `run start` and `db init-output` adapted cleanly to the long-running `serve` command.
- `--dashboard-dsn` and `--dashboard-db` can coexist with clear precedence: DSN wins, then explicit DB path, then default path.
- The local smoke test proved that the serve command starts with dashboard enabled and that HTTP snapshot plus WebSocket subscribe behavior work.

Smoke test outputs:

```text
health:
{"default_output_db":"/tmp/tmp.IZvbmjUCR8/runs/claw-output.db","ok":true}

snapshot:
{"sessionId":"smoke-run","snapshotOrdinal":"0","status":"idle","entities":[]}

websocket:
{"type":"hello","connectionId":"conn-1"}
{"type":"snapshot","sessionId":"smoke-run","ordinal":"0"}
{"type":"subscribed","sessionId":"smoke-run","sinceOrdinal":"0"}
```

### What didn't work

- My first WebSocket smoke command used `websocat -n3`, assuming `-n` accepted a message count. It does not; `-n` means `--no-close`. The corrected command used `--max-messages-rev 3`.

Exact error:

```text
error: Found argument '-3' which wasn't expected, or isn't valid in this context

USAGE:
    websocat ws://URL | wss://URL               (simple client)
    websocat -s port                            (simple server)
    websocat [FLAGS] [OPTIONS] <addr1> <addr2>  (advanced mode)
```

### What I learned

- Glazed command definitions are still usable for long-running commands that do not emit rows; `RunIntoGlazeProcessor` can decode settings and then block in server startup.
- The sessionstream WebSocket transport omits `entities` from the snapshot frame when the entity slice is empty because the envelope field has `omitempty`. Frontend code should tolerate either missing `entities` or an empty array on WebSocket snapshots.

### What was tricky to build

The subtle part was preserving CLI lifecycle ownership. The dashboard service must live for the duration of the HTTP server and be closed when `serve` exits. The implementation constructs it inside `serveHTTP`, defers `Close`, and passes only the handler option into `api.New`.

The other tricky part was documenting two similar-but-not-identical snapshot shapes: HTTP snapshots currently include `entities: []` and `snapshotOrdinal`, while WebSocket snapshot frames use `ordinal` and may omit `entities` when empty.

### What warrants a second pair of eyes

- Whether `serveHTTP` should be split into a smaller builder function to make command-level tests possible without binding a TCP listener.
- Whether `--dashboard-dsn` should create parent directories when the DSN is a `file:` path. It currently treats DSN as raw expert input and only creates directories for `--dashboard-db`.
- Whether `--disable-dashboard` should hide dashboard routes entirely or leave them mounted with `503` responses. Current behavior creates the API without a dashboard service, so mounted handlers return service unavailable.

### What should be done in the future

- Frontend implementation can begin from `design/02-frontend-designer-handoff.md`.
- Add automated WebSocket integration tests if/when a stable test helper is introduced.
- Add real stop/abort/get-state once runtime has live run handles and cancellation.

### Code review instructions

- Start with `internal/commands/root.go`, especially `NewServeCommand`, `ServeSettings`, and `serveHTTP`.
- Review `design/02-frontend-designer-handoff.md` for accuracy against `internal/api/dashboard.go`, `internal/dashboard/names.go`, and `sessionstream/pkg/sessionstream/transport/ws/server.go`.
- Validate with:
  - `go test ./internal/commands ./...`,
  - `go run ./cmd/claw-agent serve --help | rg "dashboard-(db|dsn)|disable-dashboard"`,
  - the smoke test commands in the technical details below.

### Technical details

Commands run:

```bash
gofmt -w internal/commands/root.go
go test ./internal/commands ./...
go run ./cmd/claw-agent serve --help | rg "dashboard-(db|dsn)|disable-dashboard|addr|runs-dir"
```

Smoke test command:

```bash
tmpdir=$(mktemp -d)
logfile=$tmpdir/server.log
(go run ./cmd/claw-agent serve --addr 127.0.0.1:18789 --runs-dir "$tmpdir/runs" --dashboard-db "$tmpdir/dashboard.db" >$logfile 2>&1 & echo $! >$tmpdir/pid)
pid=$(cat $tmpdir/pid)
for i in $(seq 1 60); do
  curl -fsS http://127.0.0.1:18789/healthz >/dev/null 2>&1 && break
  sleep 0.5
done
curl -fsS http://127.0.0.1:18789/healthz
curl -fsS http://127.0.0.1:18789/api/dashboard/sessions/smoke-run
printf '{"type":"subscribe","sessionId":"smoke-run","sinceOrdinal":"0"}\n' \
  | timeout 3 websocat --max-messages-rev 3 ws://127.0.0.1:18789/api/dashboard/ws
kill $pid
rm -rf $tmpdir
```

## Step 12: Frontend Scaffold — MSW, RTK Query, Remaining Components

This step populated the remaining frontend component directories (StartRunForm, DashboardShell, DebugPane, RunHeader), created MSW mock data and handlers following the go-go-host reference pattern, wired an RTK Query API slice for the dashboard HTTP endpoints, updated the Redux store to include the RTK middleware, and unified all existing Storybook stories to use shared MSW fixtures instead of inline mock data.

### Prompt Context

**User prompt (verbatim):** "Continue (read diary and docmgr skills), commit at appropriate intervals, keep a diary"

**Assistant interpretation:** Continue the frontend work from where the compacted session left off: wire wsManager into App, verify Storybook stories, update remaining components, use MSW + RTK Query, and keep a detailed diary.

**Inferred user intent:** Complete the frontend scaffold with proper tooling (MSW, RTK Query), shared test data, and wired App shell, then record the work in the diary and commit.

**Commit (code):** f890e78 — "Add remaining dashboard frontend components, MSW, and RTK Query"

### What I did

- Created `src/services/msw/fixtures.ts` with typed mock data for all entity types (runs, messages, thinking, tool execution, bash execution, raw frames), including a `streamingMessage` variant.
- Created `src/services/msw/handlers.ts` with MSW v2 handlers for dashboard HTTP endpoints (snapshot, start session, stop/abort with 501, healthz).
- Created `src/services/msw/browser.ts` (setupWorker) and `src/services/msw/server.ts` (setupServer for Node tests).
- Created `src/services/dashboardApi.ts` with RTK Query API slice exposing `useGetSnapshotQuery`, `useStartSessionMutation`, `useStopSessionMutation`, `useAbortSessionMutation`.
- Updated `src/store/store.ts` to include `dashboardApi.middleware` and `dashboardApi.reducer`.
- Updated `.storybook/preview.tsx` with MSW initialization (`msw-storybook-addon`).
- Created `StartRunForm` molecule: form with prompt, input DB path, output DB path, pi mode selector.
- Created `DashboardShell` organism: sidebar with start form + run list, main area with run header + timeline + raw frame toggle, status bar with WS status.
- Created `DebugPane` organism: slide-out panel showing raw UI event log with collapse/clear.
- Created `RunHeader` organism: run prompt, status pill, input/output paths, timestamp, error display.
- Added MSW-powered DashboardShell story (`DashboardShell.msw.stories.tsx`).
- Updated barrel exports (`molecules/index.ts`, `organisms/index.ts`).
- Generated `public/mockServiceWorker.js` via `npx msw init public/`.
- TypeScript compiles clean (`tsc --noEmit`).
- Storybook reloaded without errors on port 6009.
- Committed as `f890e78`.

### Why

The frontend scaffold had empty directories for the remaining key components and no MSW or RTK Query integration. Without MSW, Storybook stories cannot mock HTTP requests. Without RTK Query, the app cannot use generated hooks for the dashboard REST API. Without the remaining organisms, the DashboardShell cannot be rendered as a complete page.

### What worked

- The go-go-host reference project provided a clean MSW pattern: typed fixtures, handlers using `http.get`/`http.post`, `setupWorker` for browser, `setupServer` for Node.
- RTK Query's `createApi` with `fetchBaseQuery` mapped directly to the documented dashboard HTTP endpoints from the frontend handoff doc.
- The MSW Storybook addon (`msw-storybook-addon`) initialized cleanly with `initialize()` + `mswLoader`.
- All 19 stories compiled and loaded without errors.

### What didn't work

- `npx msw init public/` printed a signal-exit stack trace, but the output file was created correctly.
- No functional failures otherwise.

### What I learned

- MSW fixtures double as shared test data for Storybook stories — by importing from `services/msw/fixtures`, all stories use the same entity shapes without inline duplication.
- The `msw-storybook-addon` v2 `initialize()` call replaces the old `mswDecorator` pattern.

### What was tricky to build

The trickiest part was deciding the RTK Query API surface. The dashboard API is small (snapshot, start, stop, abort), but RTK Query tag invalidation needs to be designed so that starting a run invalidates the run list without causing infinite refetch loops. For now, `startSession` invalidates the `Run` tag while `getSnapshot` provides `Session` tags.

### What warrants a second pair of eyes

- Whether the RTK Query tag strategy (`Session` vs `Run`) will work correctly when WebSocket updates also upsert entities. The current design has dual state paths (RTK Query cache for initial loads + WebSocket reducer for live updates) that could drift if not synchronized.
- Whether `DashboardShell` should own the WS connection or whether a higher-level hook should manage connection lifecycle.

### What should be done in the future

- Wire the wsManager into the App component so that live WebSocket updates flow through the Redux store.
- Add MSW handlers for WebSocket frame simulation in Storybook.
- Consider removing the dual RTK Query + WebSocket path once WebSocket snapshots replace HTTP snapshot queries.

### Code review instructions

- Review `src/services/msw/fixtures.ts` for type correctness against `src/types/dashboard.ts`.
- Review `src/services/dashboardApi.ts` for endpoint paths matching the backend API contract.
- Review `src/components/organisms/DashboardShell/DashboardShell.tsx` for layout and prop interface.
- Run `npx tsc --noEmit` and verify Storybook loads.

### Technical details

Commands run:

```bash
ncd web && npx tsc --noEmit
npx msw init public/
```

## Step 13: macOS1 Theme Integration and App Shell Wiring

This step applied the `@go-go-golems/os-core` macos1 desktop theme to the entire claw dashboard frontend, following the same pattern used by go-go-host. It also wired the `wsManager` into the `App` component so that WebSocket connection, run selection, and debug event logging flow through the Redux store, and unified all Storybook stories to import shared MSW fixtures instead of inline mock data.

### Prompt Context

**User prompt (verbatim):** "continue. We have to use the macos1 frontend theme from go-go-os-frontend os-core. (also keep a detailed diary as you work, see skill). We haev an example site that uses the same theme at /home/manuel/workspaces/2026-05-11/go-go-host-v1/go-go-host/web . Continue"

**Assistant interpretation:** Apply the os-core macos1 desktop theme to the claw dashboard frontend, following the go-go-host reference project's import and bridge patterns.

**Inferred user intent:** Make the dashboard visually consistent with the rest of the go-go-golems ecosystem by using the shared macOS 1 retro theme, with proper token scoping through the `data-widget="hypercard"` + `theme-macos1` class convention.

**Commit (code):** c14d116 — "Apply macos1 theme, wire App shell, unify stories with shared fixtures"

### What I did

- Installed `@go-go-golems/os-core@0.1.2` via pnpm.
- Read the os-core theme architecture: `theme/index.ts` imports `tokens.css`, `shell.css`, `primitives.css`, `syntax.css`, `animations.css`; `desktop-theme-macos1.ts` adds `macos1.css` on top.
- Read go-go-host's `main.tsx` to understand the import pattern: `@go-go-golems/os-core/theme` then `@go-go-golems/os-core/desktop-theme-macos1` then a local bridge CSS.
- Read go-go-host's `macos1-bridge.css` to understand how the dashboard overrides OS desktop shell defaults (overflow, height, position) for a scrollable document layout.
- Created `src/app/macos1-bridge.css` adapting go-go-host's bridge pattern for claw-specific components: `dashboard-shell`, `run-card`, `status-pill`, `status-dot`, card molecules, start-run-form, run-header, debug-pane, markdown-renderer, streaming-cursor, collapsible-code.
- Updated `src/main.tsx` to import os-core theme, macos1 theme, and bridge CSS.
- Updated `src/App.tsx`:
  - Wrapped the entire app in `<div data-widget="hypercard" className="theme-macos1">` to activate theme tokens.
  - Connected `wsManager` on mount via `useEffect`.
  - Derived runs, selected run, and timeline entities from Redux state.
  - Wired `handleSelectRun` → `wsManager.selectRun`, `handleStartRun` → REST POST, `handleToggleRawFrames` → dispatch.
  - Conditionally rendered `DebugPane` in development when debug events exist.
- Added `debugEvents` state and `pushDebugEvent` reducer to the dashboard slice.
- Updated `wsManager.ts` to dispatch `pushDebugEvent` for each received UI event.
- Updated `.storybook/preview.tsx` to import os-core theme + macos1 + bridge and wrap stories in `<div data-widget="hypercard" className="theme-macos1">`.
- Updated all molecule and organism stories to import from `services/msw/fixtures` instead of defining inline mock data.
- TypeScript compiles clean.
- Storybook restarted without errors.
- Committed as `c14d116`.

### Why

The dashboard needs to look like it belongs to the go-go-golems ecosystem. The os-core macos1 theme provides a consistent visual language (Geneva/Chicago/Monaco fonts, black-on-white color scheme, 2px borders, pixel shadows, retro macOS System 1 aesthetics) used by go-go-host and other apps. The bridge pattern is necessary because the OS desktop shell assumes fixed-viewport windowing, but the dashboard needs a scrollable flex layout.

### What worked

- The os-core theme imports (`@go-go-golems/os-core/theme` + `desktop-theme-macos1`) resolved correctly from the pnpm package.
- The `data-widget="hypercard"` + `theme-macos1` scoping convention works identically to go-go-host.
- All existing component CSS coexists with the theme token overrides; the bridge CSS only overrides layout and adds claw-specific selectors.
- Shared MSW fixtures eliminated ~150 lines of duplicated inline mock data across 8 story files.

### What didn't work

- No compilation or runtime failures.

### What I learned

- The os-core theme token system is comprehensive: `--hc-*` variables cover layout, color, typography, buttons, chips, fields, toasts, patterns, checkboxes, listboxes, dropdowns, context menus, alerts, progress bars, tool palettes, disclosure triangles, halo targets, confirm widgets, and windowing chrome.
- The go-go-host bridge pattern overrides three key desktop shell assumptions: `overflow: hidden` → `visible`, fixed positioning → relative flow, and fixed height → auto. The claw dashboard needed the same overrides.
- The macos1 theme specifically sets `--hc-color-desktop-bg: #bfc8d8` (classic blue-gray), but the bridge overrides it to `#fff` for the dashboard scrollable document layout.

### What was tricky to build

The trickiest part was understanding which CSS properties the bridge needed to override vs which the theme tokens already handled. The OS desktop shell assumes it is a fixed-viewport window manager; the dashboard is a scrollable full-page app. The bridge must override `overflow`, `height`, `position`, `max-width`, and `margin` on the `[data-widget="hypercard"]` root and on `[data-part="windowing-icon-layer"]` and `[data-part="windowing-window"]`.

### What warrants a second pair of eyes

- Whether the bridge CSS selectors are too broad — some claw-specific selectors (`.run-card--selected`, `.start-run-form__submit`) override theme tokens and may need adjustment when theme variables change.
- Whether the `debugEvents` slice (bounded at 200 entries) is the right approach or if it should be a separate middleware/logger.
- Whether the `DashboardShell` layout (fixed sidebar + scrollable main) works well at narrow viewports; the macos1 theme has responsive breakpoints starting at 768px.

### What should be done in the future

- Verify stories render correctly in the browser with the macos1 theme applied.
- Add responsive layout handling for the dashboard shell.
- Consider extracting the theme bridge into an os-core preset or shared package if multiple apps need the same scrollable-document overrides.

### Code review instructions

- Review `src/app/macos1-bridge.css` for completeness against all claw component CSS classes.
- Review `src/App.tsx` for the `data-widget="hypercard"` wrapper and wsManager wiring.
- Review `src/main.tsx` for correct import order (tokens → macos1 → bridge).
- Run `npx tsc --noEmit` and verify Storybook starts without errors.

### Technical details

Commands run:

```bash
cd web && pnpm add @go-go-golems/os-core
npx tsc --noEmit
```

## Step 14: Theme Token Conversion — Remove All Hardcoded Dark Colors

This step converted every component CSS file from hardcoded dark-theme colors (dark backgrounds, rounded corners, blue/yellow/purple/green accents) to os-core `--hc-*` CSS custom property tokens with fallback values. It also eliminated all inline `style={{}}` attributes from components, moving those styles to CSS classes so the theme can fully control the visual appearance.

### Prompt Context

**User prompt (verbatim):** (see Step 13)

**Assistant interpretation:** Continue applying the macos1 theme by converting all remaining hardcoded CSS colors to theme tokens and removing inline styles.

**Inferred user intent:** Make the dashboard fully themeable — no hardcoded dark-theme colors anywhere, so switching themes would work without editing component CSS.

**Commit (code):** ded4a27 — "Convert all component CSS to macos1 theme tokens, remove inline styles"

### What I did

- Updated 15 CSS files to replace all hardcoded dark-theme colors with `var(--hc-*, fallback)` tokens:
  - `StatusDot.css`: replaced `border-radius: 50%` → `border-radius: 0`, added `outline: 1px solid` for square dots, tokenized colors.
  - `StreamingCursor.css`: tokenized cursor background to `--hc-color-fg`.
  - `CollapsibleCode.css`: tokenized code background to `--hc-color-alt`, borders to `--hc-color-border`.
  - `Timestamp.tsx` → added `Timestamp.css` with tokenized font and color.
  - `RunStatusPill.css`: removed `border-radius: 999px`, tokenized colors, added state variants.
  - `RunCard.css`: replaced dark backgrounds and rounded corners with square borders and tokenized colors, added `--selected` state.
  - `MessageCard.css`: tokenized all colors and borders.
  - `ThinkingCard.css`: tokenized to use `--hc-color-alt` for background, `--hc-color-muted` for text.
  - `ToolCard.css`: tokenized all colors.
  - `BashCard.css`: tokenized all colors, removed rounded borders.
  - `RawFrameCard.css`: tokenized all colors.
  - `MarkdownRenderer.css`: tokenized table, code, and pre backgrounds.
  - `RunList.css`: tokenized borders and colors.
  - `Timeline.css`: tokenized colors.
  - `RunHeader.css`: tokenized borders and colors.
  - `DashboardShell.css`: tokenized all layout and color properties.
  - `DebugPane.css`: tokenized all colors.
  - `StartRunForm.css`: tokenized all colors, removed rounded corners, replaced blue submit button with theme-primary tokens.
- Removed all inline `style={{}}` from:
  - `DashboardShell.tsx`: moved "No runs yet" text and raw-frame toggle button to CSS classes.
  - `RunCard.tsx`: moved status text to CSS class.
  - `MessageCard.tsx`: moved streaming placeholder to CSS class.
  - `Timestamp.tsx`: moved to external CSS file.
  - `DebugPane.tsx`: moved collapsed state, ordinal, and payload styles to CSS classes.
- Verified with `tsc --noEmit` — clean.
- Verified with Storybook screenshot — all stories render with consistent macos1 theme.

### Why

The components were originally written with a dark theme in mind (slate/navy backgrounds, blue/yellow/purple accents, rounded corners). When the macos1 bridge CSS tried to override these, it could only do so through `[data-widget="hypercard"].theme-macos1` selectors, which required duplicating every component's CSS. Converting the base CSS to use tokens means the theme tokens themselves control the appearance — no overrides needed.

### What worked

- Using `var(--hc-*, fallback)` with sensible fallback values means components still render correctly even without the os-core theme loaded.
- The macos1 aesthetic (white backgrounds, black 2px borders, square corners, pixel shadows, Geneva/Monaco fonts) now applies consistently across all atoms, molecules, and organisms.
- Removing inline styles eliminates the last category of hardcoded values that CSS classes cannot override.

### What didn't work

- No compilation or runtime failures.

### What I learned

- The os-core theme has separate token namespaces for different concerns: `--hc-color-*` for colors, `--hc-btn-*` for buttons, `--hc-field-*` for inputs, `--hc-font-family` / `--hc-font-size` for typography. Each component CSS file should use the most specific token available rather than always using `--hc-color-fg` / `--hc-color-bg`.
- Rounded corners are the single biggest visual giveaway that a component wasn't fully themed. The macos1 spec uses `border-radius: 0` everywhere except window chrome.
- Inline styles in React components are a theme token anti-pattern. Even `style={{ fontSize: 11 }}` prevents the theme from controlling font size. Moving these to CSS classes with `var(--hc-*)` tokens is the right approach.

### What was tricky to build

The trickiest part was the systematic audit. I had to grep for `style={{` across all `.tsx` files (excluding stories) and convert each one. Some inline styles served as conditional layout hints (e.g., the DebugPane collapsed state), which needed new CSS classes that didn't previously exist. The Timestamp component didn't even have a CSS file — it used inline styles exclusively — so I had to create `Timestamp.css`.

### What warrants a second pair of eyes

- Whether the `--hc-btn-primary-bg: #000` / `--hc-btn-primary-fg: #fff` pairing is correct for the "Start Run" button. The VLM noted it looks like a "filled dark gray block" which is intentional for macos1 primary buttons, but it could be jarring if the rest of the form is white.
- Whether status colors (green for completed, red for failed) should remain or be converted to monochrome patterns per strict macos1 spec. The current approach uses colored borders and text on a white background, which is a middle ground.
- Whether scrollbar styling should be added to match the retro aesthetic.

### What should be done in the future

- Consider adding custom scrollbar styles (`::-webkit-scrollbar`) matching the retro theme.
- Verify the Vite production build (`pnpm build`) works with os-core CSS imports.
- Add a second theme (e.g., `classic.css` or `modern.css`) to verify tokenization works for theme switching.

### Code review instructions

- Review all CSS files under `src/components/` for `var(--hc-` usage and absence of hardcoded colors.
- Grep for `style={{` in `.tsx` files (excluding `.stories.`) — there should be none with hardcoded colors.
- Run `npx tsc --noEmit` and verify Storybook.

### Technical details

Grep commands run:

```bash
grep -rn "style={{" src/components/ --include='*.tsx' | grep -v '.stories.'
grep -rn "border-radius" src/components/ --include='*.css'
grep -rn "#[0-9a-fA-F]" src/components/ --include='*.css'
```

## Step 15: Frontend Validation, Responsive Polish, and Build Output Hygiene

This step validated the macos1-themed Storybook stories in the browser, used vision feedback on desktop and mobile screenshots, added responsive layout rules for narrow viewports, confirmed the production Vite build succeeds, and ignored generated `static/dist` assets so build output does not accidentally enter commits.

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** Continue from the theme-token pass by validating visuals, finishing obvious polish, and closing out remaining frontend checklist items.

**Inferred user intent:** Keep iterating until the frontend scaffold is not just compiling but also visually credible, responsive enough for review, and operationally buildable.

**Commit (code):** 445ae25 — "Add responsive macos1 dashboard layout and ignore build output"

**Commit (code):** 3aaeff6 — "Polish mobile dashboard layout"

### What I did

- Ran `pnpm build`; Vite production build completed successfully and emitted assets under `../static/dist`.
- Added `static/dist/` to `.gitignore` because the production build writes generated artifacts outside `web/`.
- Added responsive CSS to `DashboardShell.css`:
  - stack sidebar and main content vertically below 840px,
  - remove sidebar right border and add a bottom border,
  - allow main content to flow naturally instead of trapping scroll,
  - keep status bar sticky at the bottom on narrow screens.
- Added responsive CSS to `StartRunForm.css`:
  - use a simple vertical form below 840px,
  - make inputs/select/button full-width and give controls larger touch targets.
- Added responsive CSS to `Timeline.css` to remove nested scrolling on mobile.
- Added responsive CSS to `RunHeader.css` to wrap metadata on narrow screens.
- Added responsive CSS to `RunCard.css` and `ThinkingCard.css` for larger touch targets.
- Added responsive CSS to `DebugPane.css` so it uses full viewport width on narrow screens.
- Used Playwright to inspect Storybook stories and capture screenshots:
  - `dashboard-shell-final.png` for desktop-ish story review,
  - `dashboard-shell-mobile.png` at 390x844 for mobile review,
  - `bashcard-success.png` for individual molecule review.
- Used the vision tool to review the screenshots and acted on the mobile feedback.
- Ran `npx tsc --noEmit` after changes — clean.
- Ran `pnpm build` again after responsive polish — clean.
- Updated the frontend task checklist to mark visual validation, responsive handling, and Vite production build complete.

### Why

A themed component library can compile while still feeling unfinished if it has nested scroll traps, tiny touch targets, or generated build artifacts showing up as untracked files. This step closed those review-quality gaps.

### What worked

- Storybook rendered the DashboardShell and individual molecule stories with zero application errors; the only earlier console error was a missing `favicon.svg` from Storybook static assets.
- Vite production build succeeded with os-core theme imports.
- The mobile screenshot showed that the dashboard now stacks into a single column, making the layout usable on narrow screens.

### What didn't work

- The first mobile screenshot still had nested scrolling inside the selected run timeline. The VLM called this out, so I changed `.timeline` to `overflow: visible` under 840px.
- The Vite build warns that `outDir ../static/dist` is outside the project root and will not be emptied automatically:

```text
(!) outDir /home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/static/dist is not inside project root and will not be emptied.
Use --emptyOutDir to override.
```

I did not change the build config yet; I added `static/dist/` to `.gitignore` so generated assets remain untracked.

### What I learned

- Storybook visual validation catches a different class of issue than TypeScript: nested scroll panes, cramped gutters, touch target size, and accidental visual artifacts.
- Building to a parent-level `static/dist` directory is useful for future Go embedding, but it needs deliberate ignore/cleanup policy.
- The VLM feedback loop is useful when checking before/after screenshots because it catches inconsistencies like remaining rounded corners, dark fills, and nested scroll traps that are easy to miss in text-only review.

### What was tricky to build

The subtle part was balancing desktop dashboard density with mobile usability. The dashboard wants a fixed sidebar on large screens, but on mobile that pattern becomes cramped and creates multiple scroll containers. The responsive rules now switch to natural document flow below 840px while preserving the macos1 borders and typography.

### What warrants a second pair of eyes

- Whether `static/dist/` should remain purely ignored build output or become part of a later Go embed pipeline.
- Whether the responsive breakpoint should be 840px or follow the os-core theme's 768px breakpoint.
- Whether Storybook should include explicit viewport stories for mobile DashboardShell states.

### What should be done in the future

- Add WebSocket integration tests against a running backend.
- Consider adding custom retro scrollbar styling for full macos1 fidelity.
- Consider adding `--emptyOutDir` to Vite build config if stale assets become a problem.

### Code review instructions

- Review `.gitignore` for `static/dist/`.
- Review responsive blocks in `DashboardShell.css`, `Timeline.css`, `StartRunForm.css`, and `RunHeader.css`.
- Validate with `npx tsc --noEmit`, `pnpm build`, and Storybook DashboardShell desktop/mobile screenshots.

### Technical details

Commands run:

```bash
cd web && npx tsc --noEmit
cd web && pnpm build
```

Build result:

```text
✓ 366 modules transformed.
✓ built in 1.73s
```

## Step 16: WebSocket Integration Test

This step added an automated backend WebSocket integration test for the dashboard route. The test runs the API against an in-process `httptest.Server`, dials `/api/dashboard/ws` with a real Gorilla WebSocket client, subscribes to a session, verifies the `hello`, `snapshot`, and `subscribed` frames, and confirms `ping`/`pong` behavior.

### Prompt Context

**User prompt (verbatim):** "go ahead."

**Assistant interpretation:** Proceed with the remaining checklist item: WebSocket integration testing against a running dashboard server.

**Inferred user intent:** Finish the outstanding validation work so the ticket has automated coverage for the live WebSocket transport path, not only manual `websocat` smoke commands.

**Commit (code):** d71cf87 — "Add dashboard WebSocket integration test"

### What I did

- Added `internal/api/dashboard_ws_test.go`.
- Built an in-process integration test using:
  - `runtime.New(t.TempDir())`,
  - `dashboard.NewService(dashboard.WithRuntime(rt))`,
  - `httptest.NewServer(New(rt, WithDashboard(dash)).Handler())`,
  - `websocket.DefaultDialer.Dial(...)` against the real `/api/dashboard/ws` route.
- Verified initial server `hello` frame includes a non-empty `connectionId`.
- Sent a real client subscribe frame:

```json
{"type":"subscribe","sessionId":"ws-smoke-run","sinceOrdinal":"0"}
```

- Verified the server sends both:
  - `snapshot` with `sessionId: "ws-smoke-run"` and `ordinal: "0"`,
  - `subscribed` with `sessionId: "ws-smoke-run"` and `sinceOrdinal: "0"`.
- Sent a real `ping` frame and verified the server replies with `pong`.
- Ran `gofmt`.
- Ran `go test ./internal/api ./...` successfully.
- Marked the WebSocket integration test task complete.

### Why

Manual `websocat` smoke tests proved the endpoint works, but they are not regression tests. This test exercises the full route stack and real WebSocket upgrade path in CI-compatible Go code.

### What worked

- The sessionstream WebSocket server already uses Gorilla WebSocket internally, so the test could use the standard Gorilla client without new protocol helpers.
- `httptest.NewServer` is enough to test the real API handler and WebSocket upgrade path; no external port or long-running process is needed.
- The empty session snapshot is deterministic (`ordinal: "0"`), making this a stable smoke test.

### What didn't work

- N/A. The test passed on the first validation run.

### What I learned

- The WebSocket subscribe flow sends `snapshot` and `subscribed` frames after `hello`. The test accepts either order for those two frames, which avoids coupling the test too tightly to internal send sequencing.
- Ping/pong is part of the sessionstream frame protocol and can be validated without any runtime run activity.

### What was tricky to build

The subtle part was making the test robust to frame ordering. The transport currently sends `snapshot` and `subscribed` in a predictable order, but the test maps the two received frames by `type` instead of relying on strict ordering. That keeps the test focused on protocol semantics rather than queue implementation details.

### What warrants a second pair of eyes

- Whether the WebSocket integration suite should also assert live UI events by publishing a run lifecycle event through the dashboard service. The current test covers connection, subscribe, snapshot hydration, and ping/pong but not live fanout.
- Whether the frontend `wsManager` should have its own unit tests with a mock WebSocket implementation.

### What should be done in the future

- Add live fanout integration once there is a clean public dashboard test helper for publishing backend events without invoking a real runtime run.
- Add frontend Vitest tests for `reduceUIEvent` and `DashboardWsManager` buffering behavior.

### Code review instructions

- Review `internal/api/dashboard_ws_test.go` from top to bottom; it is intentionally a black-box route test.
- Validate with `go test ./internal/api ./...`.

### Technical details

Commands run:

```bash
gofmt -w internal/api/dashboard_ws_test.go
go test ./internal/api ./...
```

## Step 17: devctl Profiles for Full Stack, Backend, and Storybook

This step replaced the older backend-only devctl setup with profile-aware orchestration for the real dashboard development modes. The default `fullstack` profile now runs both the Go backend and the Vite dashboard frontend, while the new `storybook` profile runs Storybook alone against MSW mocks.

### Prompt Context

**User prompt (verbatim):** "Create a devctl setup, with a profile for storybook as well. (see skill)"

**Assistant interpretation:** Update the repository's devctl integration following the devctl plugin-authoring skill: read the installed devctl docs, add profiles, extend the plugin to plan services for fullstack/backend/storybook modes, validate the plan, and document the workflow.

**Inferred user intent:** Make the project easy to run with one command in multiple local modes: real full-stack dashboard development and isolated Storybook design/development.

**Commit (code):** 324f50a — "Add devctl fullstack and storybook profiles"

### What I did

- Read the devctl skill and installed docs:
  - `devctl help --all`,
  - `devctl help user-guide`,
  - `devctl help scripting-guide`,
  - `devctl help plugin-authoring`,
  - `devctl help profiles-guide`.
- Updated `.devctl.yaml` with profile support:
  - `fullstack` (active default): backend + Vite frontend,
  - `backend`: backend API/WebSocket server only,
  - `storybook`: Storybook only.
- Reworked `scripts/devctl-plugin.py`:
  - added `CLAW_DEVCTL_MODE` mode selection,
  - added `CLAW_WEB_PORT` and `CLAW_STORYBOOK_PORT`,
  - added `CLAW_DASHBOARD_DB`,
  - added `prepare.run` for `pnpm install --frozen-lockfile` when web assets are needed,
  - made validation mode-aware (backend tools vs web/storybook tools),
  - made build mode-aware (`go test`, optional docker build, web typecheck),
  - planned `claw-dashboard`, `claw-web`, and `claw-storybook` services as appropriate.
- Updated `web/vite.config.ts` so the dev proxy target can be configured via `VITE_BACKEND_TARGET`, while still defaulting to `http://127.0.0.1:8787`.
- Updated `DEVCTL.md` with the new profile workflow, URLs, logs commands, override examples, and smoke-test commands.
- Updated `.gitignore` for `.devctl.override.yaml`, `__pycache__/`, and `*.pyc`.
- Validated:
  - `python3 -m py_compile scripts/devctl-plugin.py`,
  - `devctl profiles list`,
  - `devctl profiles active`,
  - `devctl plugins list`,
  - `devctl plan --timeout 60s`,
  - `devctl plan --profile storybook --timeout 60s`,
  - `go test ./...`,
  - `web npx tsc --noEmit`,
  - `web pnpm build`.

### Why

The previous devctl setup started only the backend dashboard service. After adding the React frontend and Storybook, local development needs distinct workflows: full-stack app development, backend-only API testing, and Storybook-only component design. devctl profiles are the correct way to model those modes.

### What worked

- devctl profile env cleanly selects behavior inside a single repo plugin.
- `launch.plan` can return different supervised service sets based on profile mode.
- The storybook profile plans only one service and does not require Docker or the Go backend.
- Vite proxy target is now configurable, which makes non-default backend ports possible through `.devctl.override.yaml`.

### What didn't work

- I initially ran TypeScript from the repository root with `npx tsc -p web/tsconfig.json --noEmit`; because TypeScript is installed under `web/node_modules`, this invoked the wrong `npx` path and failed with:

```text
This is not the tsc command you are looking for
```

I fixed validation by running from `web/` with `npx tsc --noEmit`.

### What I learned

- devctl profiles select plugins and inject profile env before plugin startup. A single plugin can therefore support multiple modes without duplicating plugin definitions.
- `devctl plan` does not run validation/build/prepare; it is ideal for checking `config.mutate` and `launch.plan` quickly without side effects.
- Plugin stdout discipline remains important even for Python scripts that run subprocesses; all subprocess output is logged to stderr through the plugin's `log()` helper.

### What was tricky to build

The tricky part was keeping modes distinct without making the plugin too clever. Backend mode should not require pnpm; storybook mode should not require Docker; fullstack mode should include both backend and web. The helper functions `mode_services()` and `needs_web()` keep those branches explicit.

### What warrants a second pair of eyes

- Whether fullstack should run `make docker-build` by default. It preserves the previous devctl behavior, but it can be slow; developers can override with `CLAW_DEVCTL_DOCKER_BUILD=0`.
- Whether `prepare.run` should always run `pnpm install --frozen-lockfile` or only when `web/node_modules` is absent.
- Whether the default active profile should be `fullstack` or `backend` for this repository.

### What should be done in the future

- Run `devctl up --profile storybook --force` after stopping any manually started Storybook sessions on port 6009.
- Add dynamic devctl commands for common smoke tests (healthz, WebSocket subscribe, start demo run).
- Consider a `web` profile for Vite-only frontend development against an externally managed backend.

### Code review instructions

- Review `.devctl.yaml` first to confirm profile env and service modes.
- Review `scripts/devctl-plugin.py` for stdout protocol cleanliness and mode-aware validation/build/launch behavior.
- Review `DEVCTL.md` for operator workflow accuracy.
- Validate with:
  - `devctl profiles list`,
  - `devctl plan`,
  - `devctl plan --profile storybook`,
  - `go test ./...`,
  - `cd web && npx tsc --noEmit && pnpm build`.

### Technical details

Useful commands:

```bash
devctl up --force --timeout 900s
devctl up --profile backend --force --timeout 900s
devctl up --profile storybook --force --timeout 300s
devctl logs --service claw-web --follow
devctl logs --service claw-storybook --follow
```

## Step 18: Full-Stack Smoke Test Process Output Forwarding

A real `invoice-audit-v1` smoke run exposed that the dashboard could show run status transitions but very little task activity. The root cause was that print-mode process output was recorded in the run SQLite database, but `ClawProcessOutput` events were intentionally ignored by the dashboard projector, so the selected run session had no visible timeline cards until richer RPC events existed.

I added a pragmatic print-mode projection path: stdout and stderr process lines now accumulate into per-source `ClawMessageEntity` cards, and the backend logs observer and WebSocket publish/subscription activity so the forwarding path can be traced from runtime observer to WS subscribers. I also fixed frontend preset default-value unwrapping so generated `google.protobuf.Value` defaults render as plain strings/numbers/booleans instead of `[object Object]` or `NaN`.

### Prompt Context

**User prompt (verbatim):** "potentially we might want more logging / you can also track what is going on in the session itself, to see if it properly getes forwarded to the frontend, because I'm not seeing much in terms of events...

continue"

**Assistant interpretation:** Continue the full-stack smoke test, add enough observability to understand whether runtime/session activity is being forwarded, and fix the missing event visibility if needed.

**Inferred user intent:** Verify that a real preset run is not just executing in the backend but is visibly traceable in the dashboard UI.

**Commit (code):** 5bf231449a301e4d4392c0350175dc9175aae451 — "Show process output in dashboard stream"

### What I did

- Reproduced a real `invoice-audit-v1` run through the browser and confirmed the run executed while the UI mostly showed only `ClawRunUpsert` events.
- Inspected the generated `session.jsonl` and output SQLite database for the run; the agent was active and wrote assistant/tool/user messages plus run-log rows.
- Added dashboard observer logs for run registration, run creation, status changes, and process output line forwarding.
- Added protobuf WebSocket logs for connect/disconnect, subscribe snapshots, and UI event publish fanout counts.
- Changed `ProjectClawEvent` so `ClawProcessOutput` accumulates into per-source `ClawMessageEntity` timeline/UI upserts.
- Added a projector unit test for stdout accumulation.
- Fixed `buildInitialValues()` to unwrap generated protobuf `Value` defaults into plain JS values.
- Validated with `go test ./internal/dashboard ./internal/api` and `cd web && pnpm typecheck`.

### Why

- Print-mode runs emit useful progress through process stdout/stderr and later through `session.jsonl`, but the dashboard projector was dropping `ClawProcessOutput` on the floor.
- A smoke-test operator needs visible activity while a run executes, even before the richer RPC-mode event stream is available.
- Generated protobuf defaults must be converted at the UI boundary; form controls should not receive protobuf wrapper objects.

### What worked

- Backend logs now show the exact path from observer to WebSocket fanout, including subscriber counts.
- Selecting the live run after process output had arrived loaded a snapshot with stderr/stdout message cards.
- Subsequent stdout chunks arrived as live `ClawMessageUpsert` debug events and rendered in the timeline.
- The final run status changed to `succeeded`, and the output DB contained findings, recommended actions, email drafts, agent notes, and imported session messages.

### What didn't work

- `devctl up --force --timeout 900s` still failed earlier because the devctl plugin received an almost-expired deadline and reduced `go test ./...` to a 1-second timeout.
- The first manual restart attempt did not replace the existing backend process; the new `go run` failed with:

```text
Error: listen tcp :8787: bind: address already in use
exit status 1
```

I killed the old compiled `claw-agent` process with `kill -9` and restarted the backend manually.

- The first browser form interaction exposed protobuf default-value leakage: the task textbox rendered `[object Object]`, the numeric input emitted a React `NaN` warning, and the preview request sent protobuf `Value` objects for unchanged boolean/select defaults.

### What I learned

- The agent session itself was healthy; the missing UI activity was a projection gap, not a runtime execution failure.
- The dashboard only subscribes to a run session once the run is selected; dashboard aggregate session updates alone are not enough to see per-run stdout/stderr cards.
- Snapshot hydration is important: process output published before the selected-run subscription was still visible once the run session was selected.
- Generated protobuf `Value` defaults are not valid React form values or preset API parameter values without unwrapping.

### What was tricky to build

The main sharp edge was distinguishing transport health from projection health. WebSocket hello/snapshot/subscribed and run-status events proved the transport was alive, while SQLite/session artifacts proved the agent was active. The missing piece was specifically that `ClawProcessOutput` returned no projected entity/UI event. Adding observer and WebSocket logs made that obvious because publish attempts had ordinals but zero subscribers until run selection, and later snapshots contained only the projected entities.

### What warrants a second pair of eyes

- Whether process stdout/stderr should remain represented as `ClawMessageEntity` cards or get dedicated process-output entity/card types later.
- Whether process-output messages should be marked non-streaming automatically when a run reaches a terminal status.
- Whether the backend logs should be gated behind a debug flag before production use, since stdout-heavy runs can produce many log lines.

### What should be done in the future

- Add a dedicated full-stack smoke command or script that starts a preset, selects/subscribes to the run session, and asserts at least one non-run UI event appears.
- Consider live tailing/parsing `session.jsonl` for print mode so assistant/tool/user session messages appear as richer cards, not just stdout/stderr text.
- Fix the devctl deadline propagation issue so `devctl up --timeout 900s` does not collapse build steps to a 1-second timeout.

### Code review instructions

- Start with `internal/dashboard/projector.go` and `TestProjectProcessOutputAccumulatesBySource` in `internal/dashboard/projector_test.go`.
- Review `internal/dashboard/observer.go` and `internal/dashboard/ws_proto.go` for the new tracing logs and whether their volume is acceptable.
- Review `web/src/types/presets.ts` to confirm protobuf `Value` defaults are unwrapped at the form boundary.
- Validate with:
  - `go test ./internal/dashboard ./internal/api`
  - `cd web && pnpm typecheck`
  - Browser smoke: start/select `invoice-audit-v1`, verify `ClawMessageUpsert` debug events and stdout/stderr cards render.

### Technical details

The successful smoke run after the fix was:

```text
invoice-audit-v1-20260514T183309.875741107
```

The run produced:

```text
status=succeeded
assistant=16
process_stderr=9
process_stdout=21
toolResult=22
user=1
```

The key backend trace pattern is now:

```text
dashboard observer: process output run_id=... source=stdout bytes=67
dashboard ws: publish ui session_id=... ordinal=12 events=1 subscribers=1
```

## Step 19: Make RPC Mode the Dashboard Default

The previous smoke test proved that print mode can be made visible, but it is still the wrong primary path for the dashboard because it only gives stdout/stderr in real time. RPC mode is the intended streaming path: pi emits JSONL protocol frames, the runtime maps those frames to typed dashboard events, and sessionstream forwards rich message/thinking/tool/run updates to the frontend.

I changed the runtime default from print mode to RPC mode and tightened the mapper based on a real RPC smoke run. That run produced thousands of live RPC frames, so I also fixed message identity/accumulation to avoid creating one entity per token and ignored noisy `extension_ui_request` widget frames instead of flooding the dashboard with raw-frame cards.

### Prompt Context

**User prompt (verbatim):** "go ahead, rpc mode shuold really be the main mode"

**Assistant interpretation:** Make RPC mode the default execution path for dashboard/preset runs, then validate that real runs produce rich live events.

**Inferred user intent:** Use the pi agent's structured RPC stream as the main dashboard transport source instead of relying on print-mode output or session JSONL tailing.

**Commit (code):** e8eaf91295a320153bead17c0fd602fa28a20499 — "Default dashboard runs to pi RPC mode"

### What I did

- Added `runtime.DefaultPiMode = "rpc"` and changed `StartRun` to use it when `pi_mode` is omitted.
- Changed the CLI `start --pi-mode` default from `print` to `runtime.DefaultPiMode` and updated flag help.
- Normalized empty dashboard `StartRunCommand.pi_mode` to `runtime.DefaultPiMode` before observer registration, so logs and runtime behavior agree.
- Updated RPC frame mapping so `message_update` events use stable message IDs from `responseId` / tool call IDs instead of hashing each raw delta.
- Changed text/thinking delta mapping to send accumulated text from pi partial messages, avoiding duplicate concatenation in the projector.
- Ignored high-volume `extension_ui_request` widget frames in the dashboard mapper; the runtime DB still records them, but they no longer become raw-frame UI spam.
- Added mapper tests for response-ID identity, accumulated partials, and ignoring `extension_ui_request`.
- Ran a real `invoice-audit-v1` RPC smoke run with no explicit `piMode` in the request to prove the new default is active.

### Why

RPC mode is the only mode that gives the dashboard semantic live events: assistant text, thinking, tool execution starts/updates/finishes, agent lifecycle, and raw fallback frames for unknown protocol additions. Print mode is now a fallback/debug mode, not the dashboard default.

### What worked

- A preset start request without `piMode` launched through RPC mode and completed successfully.
- The output run DB recorded `1940` RPC frames for the second smoke run, including `agent_start`, `agent_end`, `message_*`, `tool_execution_*`, `turn_*`, and `extension_ui_request` frames.
- Hydration after mapper fixes looked sane:
  - `ClawMessage`: 16 entities,
  - `ClawThinking`: 6 entities,
  - `ClawToolExecution`: 11 entities,
  - `ClawRun`: 1 entity.
- The first RPC smoke run before mapper fixes proved why stable IDs were needed: token updates created hundreds of message/thinking entities.
- Validation passed:
  - `go test ./internal/dashboard ./internal/runtime ./internal/commands ./internal/api`
  - `cd web && pnpm typecheck`

### What didn't work

- Playwright's shared browser profile became unavailable during this step, so I validated the RPC default with direct HTTP API calls and SQLite/hydration inspection instead of a fresh browser walkthrough.
- The real agent still chose to drop/recreate scenario output tables with its own schema during the RPC run. The run completed and the session transcript says it wrote task results, but the host-side scenario tables did not contain rows under the expected preset schema in my final SQLite check. This confirms the existing caveat that direct agent writes to scenario-specific output DB tables need a stricter contract/prompt/tooling follow-up.

### What I learned

- The core pi RPC stream is rich and very active; it is suitable as the dashboard's primary live source.
- The pi RPC `message_update` frame shape uses accumulated partial messages with `responseId`, not necessarily stable top-level `id` fields. Mapping each raw frame hash as a message ID is therefore wrong for streaming text.
- `extension_ui_request` can be very high volume for terminal/widget UI updates and should not be shown as raw frames in the dashboard timeline by default.

### What was tricky to build

The tricky part was that the first successful RPC run looked rich at the transport layer but poor at the projection layer: `message_update` frames were individually unique because their raw JSON changed for every token. Using `responseId` as the stable message identity and treating pi partial content as accumulated state fixed the entity explosion and aligned the mapper with the projector's authoritative-upsert model.

### What warrants a second pair of eyes

- Whether `extension_ui_request` should be fully ignored, coalesced into a widget/debug entity, or hidden behind an explicit debug toggle.
- Whether the RPC mapper should parse `assistantMessageEvent.type` more deeply instead of relying primarily on the accumulated `message.content` partial.
- The discrepancy between the agent's reported output-table writes and the final expected preset schema counts warrants a dedicated output-contract follow-up.

### What should be done in the future

- Add an automated RPC smoke test that starts a preset with omitted `piMode` and asserts nonzero `rpc_events` plus bounded `ClawMessage`/`ClawThinking` entity counts.
- Consider changing preset prompts to explicitly forbid dropping/recreating output tables and require inserting into the pre-created schema.
- Add richer mapping for `extension_error` and possibly useful extension UI events, while keeping noisy widget heartbeats out of the main timeline.

### Code review instructions

- Start with `internal/runtime/runtime.go` to confirm `DefaultPiMode` and default behavior.
- Review `internal/dashboard/commands.go` to confirm dashboard command normalization happens before observer registration.
- Review `internal/dashboard/frame_mapper.go` for stable RPC message IDs, accumulated text handling, and ignored widget frames.
- Review `internal/dashboard/frame_mapper_test.go` for the new mapper coverage.
- Validate with:
  - `go test ./internal/dashboard ./internal/runtime ./internal/commands ./internal/api`
  - `cd web && pnpm typecheck`
  - start `invoice-audit-v1` without `piMode` and verify `rpc_events > 0`.

### Technical details

Smoke command shape:

```bash
curl -fsS -X POST http://127.0.0.1:8787/api/dashboard/presets/invoice-audit-v1/start \
  -H 'content-type: application/json' \
  -d '{"parameters":{"task":"Find overdue invoices above $500, prioritize high-value accounts, and draft concise collection next actions.","minimum_amount_cents":50000,"include_email_drafts":true,"tone":"firm","today":"2026-05-14"}}'
```

Second RPC smoke run:

```text
invoice-audit-v1-20260514T185544.944463951
status=succeeded
rpc_events=1940
ClawMessage entities=16
ClawThinking entities=6
ClawToolExecution entities=11
```

## Step 20: Harden Preset Prompts with Mandatory Output Schema Contract

After switching dashboard runs to RPC mode, the agent's behavior became much easier to inspect: it can reason about the task and write SQL successfully, but it may decide to drop/recreate output tables with a schema it prefers. This step keeps the agent flexible for analysis while making the result schema contract explicit in every rendered preset prompt.

I added a generated contract block to `RenderPrompt`. The block tells the model it may create and use additional scratch/work tables, but it must write final results into the backend-provided output tables, using the provided columns, and it must not drop, recreate, alter, rename, truncate, or otherwise change those required result tables.

### Prompt Context

**User prompt (verbatim):** "1. add prompt hardening, tell the model it can create and work with any table it wants, but that it _NEEDS_ to output its results in the provided schema and tables, and is not allowed to modify them."

**Assistant interpretation:** Add prompt-level guardrails so the agent can use scratch tables freely but must preserve and populate the initialized preset output schema.

**Inferred user intent:** Prevent future runs from breaking expected output tables while preserving agent flexibility for intermediate SQL analysis.

**Commit (code):** 8c9f448b79b10b67fc21438515611052afee272a — "Harden preset output schema prompts"

### What I did

- Updated `internal/presets/preview.go` so `RenderPrompt` appends an `Output database contract (mandatory)` section to every preset prompt with an output schema.
- The contract explicitly allows scratch/work tables.
- The contract explicitly requires final results in the provided result tables and columns.
- The contract explicitly forbids mutating the required result table schemas.
- The contract includes a generated table/column listing from `Preset.OutputSchema`, including purpose, primary-key markers, required markers, and foreign-key references.
- Updated `internal/presets/preview_test.go` to assert the invoice prompt includes the contract, scratch-table allowance, schema mutation prohibition, and key output columns.
- Validated with:
  - `go test ./internal/presets ./internal/api`
  - `cd web && pnpm typecheck`
  - `go test ./...`

### Why

Natural-language instructions like "write structured results to output tables" were too weak. The agent interpreted them as permission to redesign the output schema. The prompt now distinguishes between flexible intermediate work and mandatory final-output compatibility.

### What worked

- Prompt hardening is centralized in `RenderPrompt`, so it applies to invoice, support, inventory, and future presets without duplicating boilerplate in each scenario template.
- Tests verify the concrete contract text and generated schema details for the invoice preset.
- Existing preview/materialization flow continues to work because the rendered prompt is still just text.

### What didn't work

N/A for this step. This is prompt-level hardening only; it does not yet enforce the contract at the SQLite permission or post-run validation layer.

### What I learned

The right wording is not "do not create tables" because scratch tables can be useful. The critical invariant is narrower: required result tables are backend-owned schema contracts and must remain readable by downstream code.

### What was tricky to build

The main trick was making this generic instead of editing only `invoice-audit-v1`. Since all presets already carry a structured `OutputSchema`, prompt rendering can derive the contract from the same source of truth used to initialize output databases.

### What warrants a second pair of eyes

- Whether the wording should also forbid creating triggers/views on required result tables.
- Whether `DELETE` should be completely forbidden for required result tables rather than allowed only to correct rows inserted during the current run.
- Whether scratch table names should be constrained to a prefix like `_scratch_` for easier validation later.

### What should be done in the future

- Add post-run schema validation to detect if required output tables were modified anyway.
- Add minimum row-count/content validation per preset.
- Consider adding a guarded SQL/output writer so the contract is enforced mechanically, not just via prompt.

### Code review instructions

- Review `internal/presets/preview.go`, especially `outputSchemaContract`.
- Review `internal/presets/preview_test.go` for expected contract coverage.
- Validate with `go test ./internal/presets ./internal/api`, `go test ./...`, and `cd web && pnpm typecheck`.

### Technical details

The generated contract starts with:

```text
Output database contract (mandatory):
- /data/output.db has already been initialized with the required result tables listed below.
- You may create and use additional scratch/work tables if helpful.
- You MUST write your final results into the required result tables using exactly the provided columns.
- Do NOT DROP, CREATE OR RECREATE, ALTER, RENAME, TRUNCATE, or otherwise change the schema of the required result tables.
```

## Step 21: Fix devctl Build Step Deadline Fallback

`devctl up` was still failing during the Docker image build even after `go test ./...` completed successfully. The plugin was using `ctx.deadline_ms` as an absolute Unix-millisecond deadline, but the value arriving from devctl was effectively already expired for later build steps; the helper collapsed the subprocess timeout to one second, so `make docker-build` failed immediately.

I changed the plugin deadline helper to use the normal per-step timeout whenever the incoming deadline is missing or already nearly expired. devctl can still enforce its outer operation timeout, but the plugin no longer turns expected long-running build steps into one-second subprocesses.

### Prompt Context

**User prompt (verbatim):** "❯ devctl up
2026-05-14T15:43:41.244605822-04:00 INF [claw-agent-runtime] go-test: go test ./... (cwd=/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw) plugin=claw-agent-runtime
2026-05-14T15:43:41.507645121-04:00 INF [claw-agent-runtime] ?       github.com/go-go-golems/claw-agent-runtime/cmd/claw-agent    [no test files] plugin=claw-agent-runtime
2026-05-14T15:43:41.507703691-04:00 INF ok      github.com/go-go-golems/claw-agent-runtime/internal/api    (cached) plugin=claw-agent-runtime
2026-05-14T15:43:41.507723614-04:00 INF ?       github.com/go-go-golems/claw-agent-runtime/internal/commands    [no test files] plugin=claw-agent-runtime
2026-05-14T15:43:41.507735945-04:00 INF ok      github.com/go-go-golems/claw-agent-runtime/internal/dashboard    (cached) plugin=claw-agent-runtime
2026-05-14T15:43:41.507749537-04:00 INF ?       github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/dashboard/v1    [no test files] plugin=claw-agent-runtime
2026-05-14T15:43:41.507773731-04:00 INF ?       github.com/go-go-golems/claw-agent-runtime/internal/pb/proto/claw/presets/v1    [no test files] plugin=claw-agent-runtime
2026-05-14T15:43:41.507788345-04:00 INF ok      github.com/go-go-golems/claw-agent-runtime/internal/pi    (cached) plugin=claw-agent-runtime
2026-05-14T15:43:41.507803376-04:00 INF ok      github.com/go-go-golems/claw-agent-runtime/internal/presets    (cached) plugin=claw-agent-runtime
2026-05-14T15:43:41.507909438-04:00 INF ok      github.com/go-go-golems/claw-agent-runtime/internal/runtime    (cached) plugin=claw-agent-runtime
2026-05-14T15:43:41.507939637-04:00 INF ?       github.com/go-go-golems/claw-agent-runtime/internal/session    [no test files] plugin=claw-agent-runtime
2026-05-14T15:43:41.507956138-04:00 INF ok      github.com/go-go-golems/claw-agent-runtime/internal/store    (cached) plugin=claw-agent-runtime
2026-05-14T15:43:41.507975336-04:00 INF [claw-agent-runtime] docker-build: make docker-build (cwd=/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw) plugin=claw-agent-runtime
Error: E_BUILD_FAILED: plugin=\"claw-agent-runtime\" op=\"build.run\": Command '['make', 'docker-build']' timed out after 1 seconds

  # up - Start the dev environment (config.mutate + validate.run + launch.plan + supervise)                                                                                                               
                                                                                                                                                                                                          
  --------                                                                                                                                                                                                
                                                                                                                                                                                                          
  **No examples found!**                                                                                                                                                                                  
                                                                                                                                                                                                          
  Showing a list of alternatives:                                                                                                                                                                         
                                                                                                                                                                                                          
  For more help, run: devctl help up                                                                                                                                                                      
                                                                                                                                                                                                          
  Run devctl help --ui to open the interactive help TUI.                                                                                                                                                  
                                                                                                                                                                                                          
  ## General topics                                                                                                                                                                                       
                                                                                                                                                                                                          
  Run devctl help <topic> to view a topic's page.                                                                                                                                                         
                                                                                                                                                                                                          
  • profiles-guide - Profiles and Local Overrides                                                                                                                                                          ?"

**Assistant interpretation:** Fix the devctl plugin timeout bug that makes Docker builds time out after one second.

**Inferred user intent:** Make the normal `devctl up` workflow reliable without needing manual backend/frontend startup.

**Commit (code):** 07272b69a74f3dc39308f98ac3ddb6b126ee34f0 — "Fix devctl build step deadline fallback"

### What I did

- Updated `scripts/devctl-plugin.py` `deadline_timeout()`.
- If devctl supplies no deadline, the helper still uses the normal step timeout.
- If devctl supplies a deadline with five seconds or less remaining, the helper now logs a warning and uses the step's normal timeout instead of returning `1` second.
- Validated plugin syntax with `python3 -m py_compile scripts/devctl-plugin.py`.
- Validated planning with `devctl plan --timeout 60s`.
- Stopped my manually started backend on port 8787 to avoid conflicts.
- Ran `devctl up --force --timeout 900s`; it completed successfully, including `make docker-build`, `pnpm typecheck`, `pnpm install`, and service startup.

### Why

A one-second timeout is never a useful fallback for Docker builds. If the plugin receives a stale or nearly expired deadline, devctl's outer timeout can still terminate the operation; the subprocess should not fail immediately because of a derived one-second budget.

### What worked

- `make docker-build` ran to completion instead of timing out after one second.
- `devctl up --force --timeout 900s` finished with `up complete services=2`.
- The log explicitly shows the fallback path:

```text
[claw-agent-runtime] deadline nearly expired (...s remaining); using step timeout 600s
```

### What didn't work

N/A. The reported failure mode was reproduced and fixed.

### What I learned

The `deadline_ms` value observed by this plugin can be stale or use a convention that does not match the helper's absolute-deadline assumption. The safest plugin behavior is to avoid converting a dubious deadline into a tiny subprocess timeout.

### What was tricky to build

The subtlety is that the helper is shared by multiple steps. It should still respect healthy deadlines, but it must not punish later build steps when the received deadline is already expired. The five-second threshold keeps normal bounded behavior while preventing immediate false failures.

### What warrants a second pair of eyes

- Whether devctl's `deadline_ms` semantics should be documented or whether the plugin should ignore it completely.
- Whether per-step timeouts should be configurable via env vars for slow machines.

### What should be done in the future

- Consider adding `CLAW_DEVCTL_GO_TEST_TIMEOUT`, `CLAW_DEVCTL_DOCKER_BUILD_TIMEOUT`, and `CLAW_DEVCTL_WEB_TYPECHECK_TIMEOUT` env overrides.
- Consider making Docker build optional by default once the image is current enough for local smoke testing.

### Code review instructions

- Review `scripts/devctl-plugin.py`, especially `deadline_timeout()`.
- Validate with:
  - `python3 -m py_compile scripts/devctl-plugin.py`
  - `devctl plan --timeout 60s`
  - `devctl up --force --timeout 900s`

### Technical details

The successful validation ended with:

```text
service started pid=241552 service=claw-dashboard
service started pid=241565 service=claw-web
up complete services=2
ok
```
