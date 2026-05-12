---
title: Streaming Agent Dashboard Architecture and Implementation Guide
ticket: CLAW-STREAMING-DASHBOARD
doc_type: design
status: active
intent: long-term
topics:
  - sessionstream
  - protobuf
  - react
  - rtk-query
  - storybook
  - streaming
  - dashboard
  - os-core
  - claw
  - pi-rpc
created: "2026-05-12"
version: 2
last_reviewed: "2026-05-12"
---

# Streaming Agent Dashboard Architecture and Implementation Guide

## 1. Executive Summary

This document is the complete design and implementation guide for adding a **streaming agent dashboard** to the `go-go-claw` project (`github.com/go-go-golems/claw-agent-runtime`). The dashboard replaces the current polling-based HTML/JS UI with a real-time, sessionstream-backed web application that streams live agent events as they happen.

The system has four layers:

1.  **Pi RPC ingestion layer** — the existing `internal/pi` package already connects to a `pi --mode rpc` subprocess and reads JSONL frames. We will wire these frames into the sessionstream Hub instead of (or alongside) the current SQLite polling store.
2.  **Sessionstream substrate** — the reusable `github.com/go-go-golems/sessionstream` framework provides the Hub, SchemaRegistry, projections, hydration store, and WebSocket transport. We instantiate it with claw-specific protobuf command/event/entity schemas.
3.  **Protobuf schema layer** — a new `proto/claw/dashboard/v1/dashboard.proto` defines the typed commands, events, UI events, and timeline entities that the dashboard domain emits and consumes.
4.  **React/RTK Query/Storybook frontend** — built on `@go-go-golems/os-core` (desktop widgets, theming, Redux helpers) and `@go-go-golems/os-chat` (websocket manager, timeline slice, conversation manager), with RTK Query for REST endpoints and a Storybook for every component.

The pinocchio `cmd/web-chat` example and the `gec-rag` coinvault server are reference implementations of the exact pattern we follow. The key difference is that claw's "agent" is a pi subprocess emitting JSONL RPC frames rather than an LLM provider streaming text tokens, so our protobuf events reflect that domain: run lifecycle, tool execution, bash output, agent turns, and RPC frame telemetry.

---

## 1.1 V2 Big-Brother Assessment: What Was Good, What Changes, and Why

This section records the architecture review after comparing two independent drafts. Both drafts agreed on the core direction: keep the pi RPC client, put `sessionstream` in the middle, use protobuf schemas as the contract, and build a React/RTK/os-core frontend. The important V2 work is not to choose one draft wholesale; it is to combine the simpler implementation choices from one with the stronger domain modeling from the other.

### What was good and should stay

- **sessionstream is the right substrate.** The Hub + SchemaRegistry + projections + hydration store + WebSocket fanout match the problem. Do not build a custom polling or ad-hoc WebSocket layer.
- **Protobuf-first contracts are correct.** The backend already handles structured JSONL RPC frames; protobuf gives us generated Go and TypeScript types, stable names, and reviewable schema evolution.
- **The existing pi RPC client is valuable.** `internal/pi/rpc_client.go`, `jsonl.go`, and `rpc_types.go` should remain the low-level subprocess protocol boundary. The dashboard layer should adapt these frames, not replace the client.
- **os-core is the right UI base.** The dashboard wants desktop-style windows, status areas, cards, forms, tables, and theming; os-core already provides those primitives.
- **Storybook is not optional.** Streaming UI is hard to review only through live agent runs. Each renderer needs stable mock stories for running, failed, long-output, and reconnect states.

### V2 corrections to the implementation design

1. **Use one canonical identifier: `run_id == session_id`.** The API layer should create the run id before calling `Hub.Submit`, then use that exact string as the `sessionstream.SessionId`. Avoid maintaining a second hidden mapping between run ids and session ids.

2. **Use a hybrid session model.** Use one long-lived dashboard session for aggregate updates such as run list changes, and one session per run for high-volume detail streaming. This avoids subscribing to every historical run just to update the sidebar, while preserving per-run isolation for text/tool streams.

3. **Keep the existing SQLite run store during Phase 1.** Do not delete or replace `internal/store` immediately. In the first implementation, dual-write: keep `runs`, `events`, `messages`, and `rpc_events` for backward-compatible REST/debug endpoints, and also publish typed events into sessionstream. Remove or consolidate the old store only after parity tests pass.

4. **Distinguish run lifecycle from agent lifecycle.** A run can be created, a container can start, the pi process can start, and only then can the agent emit `agent_start`. These are separate events. The schema must not collapse all of them into one `RunStarted` concept.

5. **Prefer entity-wrapper UI events.** UI events should usually wrap the materialized entity that changed: `ClawRunUpsert { ClawRunEntity run }`, `ClawMessageUpsert { ClawMessageEntity message }`, etc. This is simpler and less error-prone than separate flattened delta UI events. The frontend receives snapshots as entities and live updates as entity upserts, so both paths use the same reducer.

6. **Keep explicit domain entities for bash and thinking.** The previous simpler schema only had run/message/tool entities. That is not enough for a good agent dashboard. Bash executions and thinking/reasoning blocks deserve first-class renderers and first-class timeline entities.

7. **Keep a raw-frame escape hatch.** Add `ClawRawFrameEvent` and persist all unmodeled frames. Pi's RPC protocol may evolve; unknown frames must not disappear.

8. **Do not promise ordinal replay from the current WebSocket transport.** The existing sessionstream WebSocket adapter accepts `sinceOrdinal`, but it is advisory. Reconnect correctness in V1 comes from snapshot hydration, not from replaying missed UI deltas. If strict replay is required later, add an explicit replay endpoint or extend the transport deliberately.

9. **Batch high-frequency text deltas.** Persist raw RPC frames for traceability, but do not necessarily write one projected SQLite entity update and one WebSocket UI event for every tiny token. Add a coalescing layer that flushes message/tool output at a small interval such as 33-100ms or on segment boundaries.

10. **Avoid duplicated projection logic.** sessionstream computes UI projection and timeline projection separately against the pre-event view. If UI events wrap entities, both projections must use a shared pure reducer helper such as `ProjectClawEvent(ev, view) -> []TimelineEntity`. The UI projection wraps those same entities; the timeline projection persists them. Tests should assert the two paths stay aligned.

11. **Put app-specific code under `internal/dashboard`, not `internal/sessionstream`.** This avoids confusing the application adapter with the imported `github.com/go-go-golems/sessionstream` package.

12. **Use constants for schema names.** Do not scatter string literals like `"ClawRunUpsert"` throughout the code. Add `internal/dashboard/names.go` and use constants for command, event, UI event, and entity names.

### Final V2 shape

- **Low-level protocol:** `internal/pi` remains the JSONL subprocess client.
- **Runtime compatibility:** `internal/runtime` can keep existing store writes while adding event publication hooks.
- **Dashboard adapter:** `internal/dashboard` owns schema registration, command handlers, frame mapping, projections, and HTTP/WebSocket wiring.
- **Session model:** `dashboard` session for aggregate run-list updates; `run_id == session_id` sessions for individual run streams.
- **Frontend model:** RTK Query for REST bootstrap/control, WebSocket for live entity upserts, one generic timeline reducer for snapshots and live upserts, os-core components for rendering.

---

## 2. Problem Statement and Scope

### 2.1 Current State

The `go-go-claw` project currently provides a minimal dashboard as inline HTML/JS strings in `internal/api/server.go`:

-   The backend exposes REST endpoints: `POST /v1/runs`, `GET /v1/runs`, `GET /v1/runs/{id}/events`, `GET /v1/runs/{id}/messages`, `GET /v1/runs/{id}/rpc-events`.
-   The frontend polls these endpoints on a 1-second interval.
-   There is no WebSocket transport, no typed event model, no projection layer, and no component library.
-   The SQLite store (`internal/store`) persists runs, events, messages, and RPC events, but it is a flat append-only log with no materialized timeline view.
-   The pi RPC client (`internal/pi`) reads JSONL frames and the runtime service (`internal/runtime`) maps them into store rows, but this mapping is lossy — it collapses the rich RPC event stream into a few rows.

### 2.2 What We Want

A real-time streaming dashboard where:

-   Agent runs appear instantly and stream live updates.
-   Each pi RPC frame type (`agent_start`, `message_update`, `tool_execution_start`, `tool_execution_end`, `agent_end`, etc.) is a typed event that projects into structured timeline entities.
-   The UI renders a materialized view of the agent's current state: which turn it is on, what tool it is executing, what text it is producing, what bash commands it ran, and when it finishes.
-   The frontend uses os-core's desktop shell, DataTable, FormView, and theming to look and feel like a polished desktop application.
-   Components are developed in isolation with Storybook stories.
-   The API contract is protobuf-first: proto definitions generate both Go structs and TypeScript classes via buf.

### 2.3 Scope

In scope:

-   New protobuf schema for claw dashboard events and entities.
-   Sessionstream Hub integration in the Go backend.
-   WebSocket transport layer (reusing `sessionstream/transport/ws`).
-   React SPA with os-core, os-chat's ws/timeline patterns, and RTK Query.
-   Storybook setup for all new components.
-   Migration from the current inline HTML/JS to the SPA.

Out of scope (for this ticket):

-   Multi-user auth/authorization (the current permissive upgrader is fine for lab use).
-   Redis event bus integration (we will use the local in-memory path initially; Watermill bus can be added later).
-   JavaScript SEM reducer runtime (pinocchio's JS timeline scripts); claw can add this in a future phase.

---

## 3. Current-State Architecture (Evidence-Based)

### 3.1 go-go-claw Backend

**Entry point:** `internal/commands/root.go` → `internal/api/server.go`

**Runtime service:** `internal/runtime/runtime.go`

The `Service.StartRun` method:

1.  Validates the input SQLite DB.
2.  Creates a run record in the output SQLite DB.
3.  If `pi_mode == "rpc"`, calls `executeRPC`, otherwise calls `execute` (print mode).
4.  In `executeRPC`, it starts an `RPCClient`, sends a `PromptCommand`, then enters a select loop reading `client.Frames()`, `client.Errors()`, and `client.Done()`.

**RPC frame handling:** `internal/runtime/rpc_mapping.go`

Each frame is dispatched by `frame.Type`:

-   `agent_start` → info event
-   `agent_end` → info event + extract messages from the `messages` array
-   `message_end` → debug event
-   `tool_execution_start`, `tool_execution_update`, `tool_execution_end`, `turn_start`, `turn_end`, `message_start`, `message_update`, `queue_update`, `compaction_start`, `compaction_end`, `auto_retry_start`, `auto_retry_end`, `extension_ui_request`, `extension_error` → debug events
-   Everything else → generic `rpc_event` debug event

**Key observation:** The current mapping collapses almost all RPC event types into generic "debug" rows. The rich structure of `message_update` (which contains partial text, thinking blocks, tool calls) is discarded and only reconstructed from `agent_end`.

**Pi RPC client:** `internal/pi/rpc_client.go` + `internal/pi/jsonl.go`

-   `RPCClient` manages a subprocess, reads JSONL frames from stdout, and sends commands over stdin.
-   `ReadFrame` reads one newline-delimited JSON object.
-   `WriteCommand` serializes and writes a command + newline.
-   Frame types are only partially parsed (Type, ID, Command); the `Raw` field preserves the full JSON.

**API server:** `internal/api/server.go`

-   Routes: `GET /healthz`, `POST /v1/runs`, `GET /v1/runs`, `GET /v1/runs/{id}`, `GET /v1/runs/{id}/events`, `GET /v1/runs/{id}/messages`, `GET /v1/runs/{id}/rpc-events`.
-   Inline HTML (`indexHTML`) and JS (`appJS`) serve a basic UI that polls these endpoints.

**SQLite store:** `internal/store/store.go`

Tables: `runs`, `events`, `messages`, `rpc_events`. All append-only with auto-increment IDs. No materialized view. No cursors. No snapshot support.

### 3.2 Sessionstream Framework

**Repository:** `github.com/go-go-golems/sessionstream` (at `./sessionstream/` in the workspace)

The sessionstream framework provides the following core types and patterns:

#### 3.2.1 Hub (`pkg/sessionstream/hub.go`)

The Hub is the central orchestrator. It:

-   Holds a `SchemaRegistry` (typed protobuf schemas for commands, events, UI events, and entities).
-   Holds a `HydrationStore` (durable state: entity upserts, snapshot generation, cursors).
-   Holds a `commandRegistry` (maps command names to `CommandHandler` functions).
-   Optionally holds a `UIProjection` and a `TimelineProjection`.
-   Optionally holds a `UIFanout` (publishes projected UI events to connected clients).
-   Optionally holds a Watermill event bus for out-of-process routing.

**Submit flow (local path):**

```
Hub.Submit(ctx, sessionId, "command_name", protoPayload)
  → commandRegistry.Lookup("command_name") → CommandHandler
  → CommandHandler(ctx, cmd, session, publisher)
    → publisher.Publish(ctx, Event{Name: "event_name", Payload: protoPayload})
      → localEventPublisher → nextLocalOrdinal → projectAndApply
        → UIProjection.Project → []UIEvent
        → TimelineProjection.Project → []TimelineEntity
        → HydrationStore.Apply(sessionId, ordinal, entities)
        → UIFanout.PublishUI(sessionId, ordinal, uiEvents) → WebSocket transport
```

**Submit flow (bus path):**

```
Hub.Submit → CommandHandler → watermillEventPublisher.Publish
  → Watermill message on topic → bus subscriber → eventConsumer.handleMessage
    → decodeEventEnvelope → OrdinalAssigner.Next → Hub.projectAndApply
```

#### 3.2.2 SchemaRegistry (`pkg/sessionstream/schema.go`)

Stores prototype `proto.Message` instances keyed by logical name. Four registries:

-   `commands` — registered via `RegisterCommand(name, msg)`
-   `events` — registered via `RegisterEvent(name, msg)`
-   `uiEvents` — registered via `RegisterUIEvent(name, msg)`
-   `entities` — registered via `RegisterTimelineEntity(kind, msg)`

Used for:

-   Runtime type validation on `Submit` and `Publish`.
-   JSON decode: `DecodeCommandJSON(name, payload)` instantiates the right proto type.
-   Proto JSON marshaling: `MarshalProtoJSON(msg)` uses `protojson` with `EmitUnpopulated: false`.

#### 3.2.3 Projections (`pkg/sessionstream/projection.go`)

-   `UIProjection` maps `Event → []UIEvent` (what the browser sees).
-   `TimelineProjection` maps `Event → []TimelineEntity` (what the store persists).
-   Both receive the current `TimelineView` (read-only snapshot of existing entities) so they can make decisions based on current state (e.g., accumulate text deltas into a content field).

#### 3.2.4 HydrationStore (`pkg/sessionstream/hydration.go`)

The persistence interface with several optional extensions:

-   `HydrationStore` — base: `Apply`, `Snapshot`, `View`, `Cursor`.
-   `EventStore` — extension: `AppendEvent`, `Events`, `EventCursor` (replay log).
-   `ProjectionCursorStore` — extension: `ProjectionCursor`, `AdvanceProjectionCursor` (tracks per-projector progress).
-   `TimelineResetStore` — extension: `ClearTimeline` (full rebuild).
-   `ErrorStore` — extension: `RecordError` (DLQ for projection/fanout failures).

**SQLite implementation:** `pkg/sessionstream/hydration/sqlite/store.go`

-   Supports all store interfaces.
-   Uses WAL mode and busy_timeout for concurrent access.
-   Stores entities as JSON blobs keyed by `(session_id, kind, entity_id)`.
-   Stores events as JSON envelopes in an append-only log.

#### 3.2.5 WebSocket Transport (`pkg/sessionstream/transport/ws/server.go`)

The `Server` is both an `http.Handler` and a `UIFanout`. Client protocol:

| Frame type    | Direction | Fields                                      |
|---------------|-----------|---------------------------------------------|
| `hello`       | S→C       | `connectionId`                              |
| `subscribe`   | C→S       | `sessionId`, `sinceOrdinal` (advisory)     |
| `subscribed`  | S→C       | `sessionId`, `sinceOrdinal`                 |
| `snapshot`    | S→C       | `sessionId`, `ordinal`, `entities[]`       |
| `ui-event`    | S→C       | `sessionId`, `ordinal`, `name`, `payload`  |
| `unsubscribe`  | C→S       | `sessionId`                                 |
| `unsubscribed`| S→C       | `sessionId`                                 |
| `ping`        | C→S       | —                                           |
| `pong`        | S→C       | —                                           |
| `error`       | S→C       | `error`                                     |

Subscribe always sends a current snapshot first, then live UI events. The `sinceOrdinal` is advisory (the reference adapter does not replay missed UI events from the store; replay belongs behind an explicit API).

#### 3.2.6 Key Types Reference

```go
type SessionId string          // universal routing key
type ConnectionId string       // one WS connection
type Command struct { Name, Payload proto.Message, SessionId }
type Event struct { Name, Payload proto.Message, SessionId, Ordinal uint64 }
type UIEvent struct { Name, Payload proto.Message }
type TimelineEntity struct { Kind, Id string, Payload proto.Message, Tombstone bool }
type Snapshot struct { SessionId, Ordinal uint64, Entities []TimelineEntity }
type TimelineView interface { Get(kind, id) (TimelineEntity, bool); List(kind) []TimelineEntity; Ordinal() uint64 }
```

### 3.3 Pinocchio Chatapp Reference Implementation

**Repository:** `github.com/go-go-golems/pinocchio` (at `./pinocchio/` in the workspace)

The `cmd/web-chat` command is the canonical example of how to wire sessionstream into a real application. The pattern is:

1.  **Define protobuf schemas** in `proto/pinocchio/chatapp/v1/chat.proto`.
2.  **Register schemas** via `chatapp.RegisterSchemas(reg, plugins...)` which calls `reg.RegisterCommand`, `reg.RegisterEvent`, `reg.RegisterUIEvent`, `reg.RegisterTimelineEntity` for each type.
3.  **Create a Hub** with `sessionstream.NewHub(WithSchemaRegistry(reg), WithHydrationStore(store), WithUIFanout(ws))`.
4.  **Install command handlers** via `chatapp.Install(hub, engine)` which calls `hub.RegisterCommand("start_inference", handler)`.
5.  **Register projections** via `hub.RegisterUIProjection(...)` and `hub.RegisterTimelineProjection(...)`.
6.  **Mount the WebSocket** handler at `/api/chat/ws`.
7.  **Mount REST endpoints** for session creation, message submission, and snapshot retrieval.

The chatapp protobuf defines:

-   Commands: `StartInferenceCommand`, `StopInferenceCommand`.
-   Events: `ChatRunStarted`, `ChatTextDelta`, `ChatTextSegmentFinished`, `ChatToolCallStarted`, `ChatToolResultReady`, etc.
-   Entities: `ChatMessageEntity`, `ToolCallEntity`, `ToolResultEntity`.

The **projection** functions (`pkg/chatapp/projections.go`) are pure functions that map each event type to timeline entities. For example, `ChatTextDelta` appends text to the `ChatMessageEntity` with a matching `message_id` by reading the current entity from `TimelineView`.

### 3.4 GEC-RAG Coinvault Reference

**Repository:** `github.com/go-go-golems/gec-rag` (at `/home/manuel/code/gec/2026-03-16--gec-rag/`)

Coinvault extends the chatapp pattern with **domain-specific widget entities** defined in `proto/coinvault/widgets/v1/widgets.proto`:

-   `CoinVaultInventoryCardsEntity` — a card-view widget showing coin inventory items.
-   `CoinVaultInventoryTableEntity` — a data table widget.
-   `CoinVaultStatsRowEntity` — a stats row widget.
-   `CoinVaultStockAlertEntity` — a stock alert widget.
-   `CoinVaultProjectionErrorEntity` — a projection error widget.

This demonstrates the pattern for **adding domain-specific protobuf entities** that the UI renders as rich widgets (cards, tables, stats rows) rather than plain chat messages. Our claw dashboard will follow the same pattern: instead of coin inventory cards, we will have `ClawRunEntity`, `ClawToolExecutionEntity`, `ClawBashOutputEntity`, etc.

### 3.5 os-core and os-chat Frontend Framework

**Repository:** `github.com/go-go-golems/go-go-os-frontend` (at `/home/manuel/code/wiesen/go-go-golems/go-go-os-frontend/`)

#### 3.5.1 os-core (`packages/os-core`)

NPM package: `@go-go-golems/os-core` (private, published to GitHub npm registry).

Provides:

-   **Desktop shell**: `DesktopShell`, `openWindow`, window management, menu bar, icon layer, windowing state via `windowingSlice`.
-   **Widget library**: `DataTable`, `FormView`, `DetailVew`, `ReportView`, `FilterBar`, `Btn`, `Chip`, `Toast`, `AlertDialog`, `ContextMenu`, `ToolPalette`, `ProgressBar`, `TabControl`, `DisclosureTriangle`, `ListView`, `FilePickerDropzone`, `RatingPicker`, `HaloTarget`, `RequestActionBar`, etc.
-   **Card DSL**: `generateCardStories` utility for rapidly building card-based views from data.
-   **Theming**: `HyperCardTheme` component, CSS variable packs (`classic.css`, `modern.css`), `PARTS` token map for `data-part` styling.
-   **Redux helpers**: `notificationsSlice`, `showToast`/`clearToast` actions.
-   **Parts system**: The `PARTS` constant maps semantic part names (e.g., `data-part="data-table"`) to CSS selectors, enabling consistent theming across all widgets.
-   **Diagnostics**: FPS monitor, Redux perf tracker.

Peer dependencies: `@reduxjs/toolkit ^2.0.0`, `react ^18 || ^19`, `react-redux ^9.0.0`.

#### 3.5.2 os-chat (`packages/os-chat`)

The os-chat package provides the chat-specific infrastructure that we will adapt for the claw dashboard:

-   **`WsManager`** (`src/chat/ws/wsManager.ts`): Reconnect-aware WebSocket manager that handles subscribe/unsubscribe, snapshot processing, and UI event dispatch to Redux.
-   **`ConversationManager`** (`src/chat/runtime/conversationManager.ts`): Manages per-conversation WebSocket sessions with reference counting and grace-period disconnect.
-   **`chatSessionSlice`** (`src/chat/state/chatSessionSlice.ts`): Redux slice tracking connection status, active session, etc.
-   **`timelineSlice`** (`src/chat/state/timelineSlice.ts`): Redux slice with `upsertEntity`, `rekeyEntity`, `deleteEntity`, `clear` actions. Entities stored as `{byId, order}` with version-aware merge.
-   **Chat components**: `StreamingChatView`, `ChatConversationWindow`, `ChatSidebar`, `ChatView`, `ChatWindow`, `ChatProfileSelector`, `StatsFooter`.
-   **Renderers**: Built-in renderers for chat message bubbles, tool call cards, thinking blocks.
-   **SEM (protobuf)**: Generated TypeScript protobuf types from `@bufbuild/protobuf` for `sem.base.*` and `sem.timeline.*`.

---

## 4. Gap Analysis

| Aspect                     | Current State (claw)            | Target State                              | Gap                                                                                             |
|----------------------------|----------------------------------|-------------------------------------------|-------------------------------------------------------------------------------------------------|
| Event model                | Raw JSONL frames → SQLite rows   | Typed protobuf events → projections       | No protobuf schema; no projection layer                                                         |
| Transport                  | HTTP polling (1s)                | WebSocket + snapshot + live UI events     | No WebSocket; no fanout                                                                         |
| Frontend framework         | Inline HTML/JS strings           | React SPA with os-core/os-chat components | No React app; no component library                                                              |
| Component development      | None                             | Storybook per-component                   | No Storybook setup                                                                              |
| REST API                   | Polling endpoints                | RTK Query with cache + invalidation       | No RTK Query; no typed API client                                                               |
| Timeline state             | Append-only SQLite rows          | Materialized entity view via sessionstream | No hydration store; no Snapshot support                                                         |
| Protobuf code generation   | None                             | buf + protoc-gen-es for Go + TS           | No proto files; no buf configuration                                                            |
| Session model              | Run-centric (1 run = 1 pi exec)  | Session-centric (sessionId as routing key)| No SessionId concept; runs are independent                                                      |
| Desktop shell              | None                             | os-core DesktopShell with windowing        | No desktop integration                                                                          |

---

## 5. Proposed Architecture

### 5.1 System Overview Diagram

```
┌──────────────────────────────────────────────────────────────────────┐
│                        Browser (React SPA)                            │
│                                                                      │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────────────────────┐  │
│  │  DesktopShell│  │ RTK Query    │  │  WsManager (os-chat adapted) │  │
│  │  (os-core)   │  │ (REST API)   │  │  ↕ WebSocket                 │  │
│  └──────┬───────┘  └──────┬───────┘  └──────────────┬───────────────┘  │
│         │                 │                          │                  │
│  ┌──────▼─────────────────▼──────────────────────────▼───────────────┐  │
│  │                    Redux Store (RTK)                               │  │
│  │  ┌──────────────┐ ┌──────────────┐ ┌────────────────────────────┐ │  │
│  │  │ timelineSlice│ │ runsApi      │ │ dashboardSessionSlice      │ │  │
│  │  │ (entities)   │ │ (RTK Query)  │ │ (connection, subscriptions)│ │  │
│  │  └──────────────┘ └──────────────┘ └────────────────────────────┘ │  │
│  └───────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────┘
         │ HTTP REST                │ WebSocket
         ▼                          ▼
┌──────────────────────────────────────────────────────────────────────┐
│                      Go Backend                                      │
│                                                                      │
│  ┌──────────────┐    ┌─────────────────────────────────────────────┐ │
│  │ HTTP ServeMux │    │            Sessionstream Hub                │ │
│  │               │    │                                             │ │
│  │ POST /api/    │    │  ┌─────────┐ ┌──────────┐ ┌─────────────┐  │ │
│  │  dashboard/   │───▶│  │ Schema  │ │ Command  │ │ UIProjection│  │ │
│  │  sessions     │    │  │ Registry│ │ Registry │ │             │  │ │
│  │               │    │  └─────────┘ └──────────┘ └──────┬──────┘  │ │
│  │ POST /api/    │    │                                    │         │ │
│  │  dashboard/   │    │  ┌──────────┐ ┌────────────────────┘         │ │
│  │  sessions/:id │    │  │Hydration │ │ TimelineProjection          │ │
│  │  /messages    │    │  │ Store    │ │                             │ │
│  │               │    │  │(SQLite)  │ │                             │ │
│  │ GET /api/     │    │  └──────────┘ └─────────────────────────────┘ │ │
│  │  dashboard/ws │◀───│                                             │ │
│  │               │    │  ┌──────────────────────────────────────┐   │ │
│  └───────────────┘    │  │  UIFanout → WebSocket Transport     │   │ │
│                       │  └──────────────────────────────────────┘   │ │
│                       └─────────────────────────────────────────────┘ │
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────────┐│
│  │                    Pi RPC Bridge                                  ││
│  │                                                                  ││
│  │  RPCClient ──JSONL──▶ FrameMapper ──▶ Hub.Submit(command)       ││
│  │                         │                                         ││
│  │                         └──▶ Hub.Publish(event) for each frame   ││
│  └──────────────────────────────────────────────────────────────────┘│
└──────────────────────────────────────────────────────────────────────┘
         │ subprocess
         ▼
┌──────────────────────────────────────────────────────────────────────┐
│              Pi Agent (docker or local)                               │
│              pi --mode rpc --session /session/...                     │
└──────────────────────────────────────────────────────────────────────┘
```

### 5.2 Data Flow: From Pi RPC to Browser

This section traces the complete lifecycle of one agent run from start to finish.

#### 5.2.1 Run Creation

1.  Browser sends `POST /api/dashboard/sessions` with `{ "input_db_path": "...", "prompt": "...", "agent_image": "..." }`.
2.  Backend creates a new `run_id` and uses that exact value as `sessionstream.SessionId` (`run_id == session_id`).
3.  Backend calls `Hub.Submit(ctx, sessionstream.SessionId(runID), "start_run", &clawv1.StartRunCommand{RunId: runID, ...})`.
4.  The `start_run` command handler:
    -   Validates input DB.
    -   Creates or opens the legacy output SQLite store for compatibility.
    -   Publishes `ClawRunCreated` and `ClawRunStatusChanged(starting)`.
    -   Starts the `RPCClient` subprocess.
    -   Sends the initial `PromptCommand` to pi.
    -   Publishes `ClawRunStatusChanged(running)` when the subprocess is active.
5.  The run lifecycle events flow through:
    -   `TimelineProjection` → `ClawRunEntity` → `HydrationStore.Apply` → persisted.
    -   `UIProjection` → `ClawRunUpsert` and dashboard-session `ClawRunListChanged` → WebSocket → browser.
6.  Browser receives `ui-event` frames containing entity-wrapper upserts, feeds them into the same `timelineSlice` reducer used for snapshots, and the run appears in the dashboard as "starting"/"running".

#### 5.2.2 Live Streaming (message_update, tool_execution_start, etc.)

1.  Pi emits `{"type":"message_update","message":{"role":"assistant","content":[{"type":"text","text":"I'll "}]}}` on stdout.
2.  `RPCClient.readStdout` reads the frame, sends it on `frames` channel.
3.  The RPC bridge's frame handler calls `Hub.Submit(ctx, sessionId, "pi_frame", &clawv1.PiFrameCommand{RawJson: rawFrameJson})` or, more granularly, dispatches to specific commands based on frame type:
    -   `message_update` → `Hub.Submit(ctx, sid, "agent_message_delta", &clawv1.AgentMessageDeltaCommand{...})`
    -   `tool_execution_start` → `Hub.Submit(ctx, sid, "tool_execution_started", &clawv1.ToolExecutionStartedCommand{...})`
4.  Each command handler publishes a corresponding event.
5.  A shared pure projector maps events to entity upserts. The timeline projection persists those entities; the UI projection wraps the same entities in UI events:
    -   `ClawAgentTextDelta` → `ClawMessageEntity` → `ClawMessageUpsert`.
    -   `ClawAgentThinkingDelta` → `ClawThinkingEntity` → `ClawThinkingUpsert`.
    -   `ClawToolExecutionStarted` → `ClawToolExecutionEntity` → `ClawToolExecutionUpsert`.
6.  High-frequency text/tool deltas may be coalesced by the bridge before projection so the raw `rpc_events` table remains complete while the UI and hydration store receive fewer, larger upserts.
7.  The `UIFanout` pushes entity-wrapper UI events to all WebSocket connections subscribed to this run session.
8.  Browser receives the UI events, upserts entities in `timelineSlice`, and the UI re-renders the streaming text, thinking blocks, bash executions, and tool execution cards in real time.

#### 5.2.3 Run Completion

1.  Pi emits `{"type":"agent_end","messages":[...]}`.
2.  The RPC bridge publishes `ClawAgentEnded` and then `ClawRunStatusChanged(succeeded/failed)`.
3.  Projections update the `ClawRunEntity` (status=succeeded/failed) and finalize all open entities.
4.  The WebSocket delivers the status update to the browser.
5.  The dashboard marks the run as completed and stops showing the streaming indicator.

### 5.3 Protobuf Schema Design

All claw dashboard domain types go into `proto/claw/dashboard/v1/dashboard.proto`.

#### 5.3.1 Design Principles

-   **Command types** represent requests entering the system (what the user or the RPC bridge sends).
-   **Event types** represent things that happened in the backend (what gets projected and stored).
-   **UI event types** are the stripped-down payloads that travel over the WebSocket to the browser.
-   **Entity types** are the materialized state persisted in the hydration store and sent as snapshot entities.
-   The schema mirrors the pi RPC frame taxonomy, but with typed fields instead of raw JSON blobs.
-   We do NOT try to model every possible pi RPC frame variant in v1. Instead, we define the most important ones and have a `ClawRawFrameEvent` catch-all for the rest.

#### 5.3.2 Proto Schema

```protobuf
syntax = "proto3";

package claw.dashboard.v1;

option go_package = "github.com/go-go-golems/claw-agent-runtime/internal/pb/claw/dashboard/v1;clawdashboardv1";

// ─────────────────────────────────────────────
// Commands (entering the Hub)
// ─────────────────────────────────────────────

message StartRunCommand {
  // V2 invariant: the HTTP/API layer creates run_id first and uses it as
  // sessionstream.SessionId. Keeping run_id explicit in the command makes logs,
  // test fixtures, and legacy /v1/runs compatibility less surprising.
  string run_id = 1;
  string input_db_path = 2;
  string output_db_path = 3;
  string agent_image = 4;
  string prompt = 5;
  string session_path = 6;
  string pi_home_path = 7;
  bool pi_home_read_only = 8;
  bool no_docker = 9;
  string pi_mode = 10; // "rpc" for streaming dashboard runs; "print" remains legacy/debug.
}

message StopRunCommand {
  string run_id = 1;
}

// AbortRunCommand is the hard-stop command. Prefer StopRunCommand for graceful
// cancellation when pi can still answer stdin commands.
message AbortRunCommand {
  string run_id = 1;
}

message GetRunStateCommand {
  string run_id = 1;
}

// ─────────────────────────────────────────────
// Events (published by command handlers and the pi RPC bridge)
// ─────────────────────────────────────────────

// Run lifecycle: owned by claw-agent-runtime, not by pi. A run can be created
// before a container starts and before pi emits agent_start.
message ClawRunCreated {
  string run_id = 1;
  string input_db_path = 2;
  string output_db_path = 3;
  string agent_image = 4;
  string prompt = 5;
  int64 started_at_ms = 6;
}

message ClawRunStatusChanged {
  string run_id = 1;
  string status = 2; // "starting" | "running" | "succeeded" | "failed" | "cancelled"
  string error = 3;
  int64 finished_at_ms = 4;
  int64 duration_ms = 5;
}

// Agent lifecycle: emitted from pi RPC frames.
message ClawAgentStarted {
  string run_id = 1;
}

message ClawAgentEnded {
  string run_id = 1;
  string status = 2;
}

// Agent message streaming.
message ClawAgentTextDelta {
  string run_id = 1;
  string message_id = 2;
  string role = 3;
  string chunk = 4;
  string accumulated_text = 5;
  bool streaming = 6;
}

message ClawAgentTextFinished {
  string run_id = 1;
  string message_id = 2;
  string role = 3;
  string text = 4;
  string finish_reason = 5;
}

// Agent thinking/reasoning.
message ClawAgentThinkingDelta {
  string run_id = 1;
  string message_id = 2;
  string chunk = 3;
  string accumulated_text = 4;
  bool streaming = 5;
}

message ClawAgentThinkingFinished {
  string run_id = 1;
  string message_id = 2;
  string text = 3;
}

// Tool execution.
message ClawToolExecutionStarted {
  string run_id = 1;
  string tool_call_id = 2;
  string tool_name = 3;
  string input = 4;
}

message ClawToolExecutionUpdate {
  string run_id = 1;
  string tool_call_id = 2;
  string output_delta = 3;
  string accumulated_output = 4;
}

message ClawToolExecutionFinished {
  string run_id = 1;
  string tool_call_id = 2;
  string tool_name = 3;
  string result = 4;
  string status = 5; // "completed" | "failed"
  int64 duration_ms = 6;
}

// Turn lifecycle.
message ClawTurnStarted {
  string run_id = 1;
  string turn_id = 2;
}

message ClawTurnFinished {
  string run_id = 1;
  string turn_id = 2;
}

// Bash execution, extracted from bashExecution messages and/or tool frames.
message ClawBashExecution {
  string run_id = 1;
  string execution_id = 2;
  string command = 3;
  string output = 4;
  int32 exit_code = 5;
}

// Process output is still useful for Docker/pi stderr and legacy print mode,
// but it is not the primary structured transcript model.
message ClawProcessOutput {
  string run_id = 1;
  string source = 2; // "stdout" | "stderr"
  string line = 3;
}

// Catch-all for pi RPC frames we don't model explicitly. Store exact JSON bytes
// as a string so operators can inspect unknown protocol additions later.
message ClawRawFrameEvent {
  string run_id = 1;
  string frame_type = 2;
  string raw_json = 3;
}

// ─────────────────────────────────────────────
// Timeline Entities (persisted in hydration store)
// ─────────────────────────────────────────────

message ClawRunEntity {
  string run_id = 1;
  string input_db_path = 2;
  string output_db_path = 3;
  string agent_image = 4;
  string status = 5;
  string error = 6;
  int64 started_at_ms = 7;
  int64 finished_at_ms = 8;
  int64 duration_ms = 9;
  string prompt = 10;
}

message ClawMessageEntity {
  string message_id = 1;
  string run_id = 2;
  string role = 3;
  string text = 4;
  bool streaming = 5;
  string finish_reason = 6;
  string parent_message_id = 7;
  int64 created_at_ms = 8;
  int64 updated_at_ms = 9;
}

message ClawToolExecutionEntity {
  string tool_call_id = 1;
  string run_id = 2;
  string tool_name = 3;
  string input = 4;
  string result = 5;
  string status = 6;
  int64 started_at_ms = 7;
  int64 finished_at_ms = 8;
  int64 duration_ms = 9;
}

message ClawBashExecutionEntity {
  string execution_id = 1;
  string run_id = 2;
  string command = 3;
  string output = 4;
  int32 exit_code = 5;
  int64 executed_at_ms = 6;
}

message ClawThinkingEntity {
  string message_id = 1;
  string run_id = 2;
  string text = 3;
  bool streaming = 4;
  string parent_message_id = 5;
}

message ClawRawFrameEntity {
  string frame_id = 1;
  string run_id = 2;
  string frame_type = 3;
  string raw_json = 4;
  int64 observed_at_ms = 5;
}

// ─────────────────────────────────────────────
// UI Events (delivered over WebSocket)
// ─────────────────────────────────────────────
// V2 uses entity-wrapper UI events. Snapshots and live events therefore feed
// the same frontend reducer path: upsert entity by kind/id.

message ClawRunUpsert {
  ClawRunEntity run = 1;
}

message ClawMessageUpsert {
  ClawMessageEntity message = 1;
}

message ClawToolExecutionUpsert {
  ClawToolExecutionEntity tool_execution = 1;
}

message ClawBashExecutionUpsert {
  ClawBashExecutionEntity bash_execution = 1;
}

message ClawThinkingUpsert {
  ClawThinkingEntity thinking = 1;
}

message ClawRawFrameUpsert {
  ClawRawFrameEntity raw_frame = 1;
}

message ClawRunListChanged {
  repeated ClawRunEntity runs = 1;
}
```

### 5.4 Pi RPC Frame-to-Event Mapping

The RPC bridge translates each pi JSONL frame type into one or more sessionstream commands, which the handlers then map to typed events. Here is the full mapping table:

| Pi RPC Frame Type          | Command Dispatched             | Events Published                 | Entity Updates                    | UI Events |
|----------------------------|--------------------------------|----------------------------------|-----------------------------------|-----------|
| API starts run             | `start_run`                    | `ClawRunCreated`, `ClawRunStatusChanged(starting)` | Upsert `ClawRunEntity` | `ClawRunUpsert`, dashboard-session `ClawRunListChanged` |
| subprocess/container starts| internal bridge event          | `ClawRunStatusChanged(running)`  | Upsert `ClawRunEntity` | `ClawRunUpsert`, dashboard-session `ClawRunListChanged` |
| `agent_start`              | (no command, direct publish)   | `ClawAgentStarted`               | Upsert `ClawRunEntity` (agent_active=true if added later) | `ClawRunUpsert` |
| `agent_end`                | (direct publish)               | `ClawAgentEnded`, `ClawRunStatusChanged(succeeded/failed)` | Upsert `ClawRunEntity` | `ClawRunUpsert`, dashboard-session `ClawRunListChanged` |
| `message_start`            | (direct publish)               | `ClawAgentTextDelta` (role, empty chunk) | Upsert `ClawMessageEntity` (streaming=true) | `ClawMessageUpsert` |
| `message_update`           | `agent_message_delta` or coalesced bridge flush | `ClawAgentTextDelta`, `ClawAgentThinkingDelta`, possibly `ClawToolExecutionStarted` | Upsert `ClawMessageEntity`, `ClawThinkingEntity`, or `ClawToolExecutionEntity` | matching `*Upsert` event |
| `message_end`              | (direct publish)               | `ClawAgentTextFinished`, `ClawAgentThinkingFinished` | Upsert message/thinking entity (streaming=false, finish_reason) | `ClawMessageUpsert` / `ClawThinkingUpsert` |
| `turn_start`               | (direct publish)               | `ClawTurnStarted`                | Optional future `ClawTurnEntity`; v1 can leave as raw/status metadata | optional raw/debug upsert |
| `turn_end`                 | (direct publish)               | `ClawTurnFinished`               | Optional future `ClawTurnEntity` | optional raw/debug upsert |
| `tool_execution_start`     | `tool_execution_started`       | `ClawToolExecutionStarted`       | Upsert `ClawToolExecutionEntity` (status=executing) | `ClawToolExecutionUpsert` |
| `tool_execution_update`    | coalesced `tool_execution_update` | `ClawToolExecutionUpdate`      | Upsert `ClawToolExecutionEntity` (append/coalesce output) | `ClawToolExecutionUpsert` |
| `tool_execution_end`       | `tool_execution_finished`      | `ClawToolExecutionFinished`      | Upsert `ClawToolExecutionEntity` (status=completed/failed) | `ClawToolExecutionUpsert` |
| bashExecution message      | extracted from message or tool payload | `ClawBashExecution`       | Upsert `ClawBashExecutionEntity` | `ClawBashExecutionUpsert` |
| process stdout/stderr      | internal bridge event          | `ClawProcessOutput`              | Optional debug/raw entity; keep legacy message rows | optional raw/debug upsert |
| `compaction_start`/`end`   | (raw frame)                    | `ClawRawFrameEvent`              | Upsert `ClawRawFrameEntity`       | `ClawRawFrameUpsert` |
| `queue_update`             | (raw frame)                    | `ClawRawFrameEvent`              | Upsert `ClawRawFrameEntity`       | `ClawRawFrameUpsert` |
| `auto_retry_start`/`end`   | (raw frame)                    | `ClawRawFrameEvent`              | Upsert `ClawRawFrameEntity`       | `ClawRawFrameUpsert` |
| `extension_ui_request`     | (raw frame)                    | `ClawRawFrameEvent`              | Upsert `ClawRawFrameEntity`       | `ClawRawFrameUpsert` |
| `extension_error`          | (raw frame)                    | `ClawRawFrameEvent`              | Upsert `ClawRawFrameEntity`       | `ClawRawFrameUpsert` |
| `response` (command ack)   | (no timeline event unless debug enabled) | — or `ClawRawFrameEvent` in debug mode | — or raw/debug entity | — |

**Note on `message_update` content extraction:** The pi `message_update` frame has a nested `message` object with `role` and `content` fields. The content may be:

-   A plain string.
-   An array of content blocks: `[{type:"text", text:"..."}, {type:"thinking", thinking:"..."}, {type:"toolCall", name:"..."}]`.

The RPC bridge must parse these content blocks and dispatch the appropriate command(s) for each. Pseudocode:

```go
func mapMessageUpdate(frame Frame) []Command {
    var msg struct {
        Role    string          `json:"role"`
        Content json.RawMessage `json:"content"`
    }
    json.Unmarshal(frame.Raw, &msg)
    
    // Try plain string content
    var text string
    if json.Unmarshal(msg.Content, &text) == nil {
        return []Command{AgentMessageDelta(role, text)}
    }
    
    // Try array of content blocks
    var blocks []map[string]any
    if json.Unmarshal(msg.Content, &blocks) != nil {
        return []Command{RawFrame(frame.Type, frame.Raw)}
    }
    
    var cmds []Command
    for _, block := range blocks {
        switch block["type"] {
        case "text":
            cmds = append(cmds, AgentMessageDelta(msg.Role, block["text"].(string)))
        case "thinking":
            cmds = append(cmds, AgentThinkingDelta(block["thinking"].(string)))
        case "toolCall":
            cmds = append(cmds, ToolExecutionStarted(block["name"].(string), block))
        }
    }
    return cmds
}
```

### 5.5 Projection Functions

V2 uses **one shared pure projection helper** and two thin sessionstream adapters. This avoids the most common implementation bug in this architecture: the UI projection and timeline projection accidentally deriving different entity payloads for the same backend event.

Important sessionstream detail: `Hub.projectAndApply` computes the UI projection and timeline projection from the same pre-event `TimelineView`, then applies timeline entities, then fans out UI events. Therefore, if the UI event should contain the updated entity, the UI projection must not try to read it from the store after apply. It must call the same reducer helper that the timeline projection calls.

```go
// internal/dashboard/projector.go

type ProjectedUpsert struct {
    Entity  sessionstream.TimelineEntity
    UIEvent sessionstream.UIEvent
}

func ProjectClawEvent(ctx context.Context, ev sessionstream.Event, view sessionstream.TimelineView, now time.Time) ([]ProjectedUpsert, error) {
    switch payload := ev.Payload.(type) {
    case *clawv1.ClawRunCreated:
        entity := &clawv1.ClawRunEntity{
            RunId:        payload.GetRunId(),
            InputDbPath:  payload.GetInputDbPath(),
            OutputDbPath: payload.GetOutputDbPath(),
            AgentImage:   payload.GetAgentImage(),
            Prompt:       payload.GetPrompt(),
            Status:       "starting",
            StartedAtMs:  payload.GetStartedAtMs(),
        }
        return wrapRun(entity), nil

    case *clawv1.ClawRunStatusChanged:
        entity := currentRunEntity(view, payload.GetRunId())
        entity.RunId = payload.GetRunId()
        entity.Status = payload.GetStatus()
        entity.Error = payload.GetError()
        entity.FinishedAtMs = payload.GetFinishedAtMs()
        entity.DurationMs = payload.GetDurationMs()
        return wrapRun(entity), nil

    case *clawv1.ClawAgentTextDelta:
        entity := currentMessageEntity(view, payload.GetMessageId())
        entity.RunId = payload.GetRunId()
        entity.MessageId = payload.GetMessageId()
        entity.Role = payload.GetRole()
        if payload.GetAccumulatedText() != "" {
            entity.Text = payload.GetAccumulatedText()
        } else {
            entity.Text += payload.GetChunk()
        }
        entity.Streaming = payload.GetStreaming()
        entity.UpdatedAtMs = now.UnixMilli()
        return wrapMessage(entity), nil

    case *clawv1.ClawAgentThinkingDelta:
        entity := currentThinkingEntity(view, payload.GetMessageId())
        entity.RunId = payload.GetRunId()
        entity.MessageId = payload.GetMessageId()
        if payload.GetAccumulatedText() != "" {
            entity.Text = payload.GetAccumulatedText()
        } else {
            entity.Text += payload.GetChunk()
        }
        entity.Streaming = payload.GetStreaming()
        return wrapThinking(entity), nil

    case *clawv1.ClawToolExecutionStarted:
        entity := &clawv1.ClawToolExecutionEntity{
            RunId:       payload.GetRunId(),
            ToolCallId:  payload.GetToolCallId(),
            ToolName:    payload.GetToolName(),
            Input:       payload.GetInput(),
            Status:      "executing",
            StartedAtMs: now.UnixMilli(),
        }
        return wrapTool(entity), nil

    case *clawv1.ClawToolExecutionUpdate:
        entity := currentToolEntity(view, payload.GetToolCallId())
        entity.RunId = payload.GetRunId()
        entity.ToolCallId = payload.GetToolCallId()
        if payload.GetAccumulatedOutput() != "" {
            entity.Result = payload.GetAccumulatedOutput()
        } else {
            entity.Result += payload.GetOutputDelta()
        }
        entity.Status = "executing"
        return wrapTool(entity), nil

    case *clawv1.ClawRawFrameEvent:
        entity := &clawv1.ClawRawFrameEntity{
            FrameId:      stableFrameID(payload.GetRunId(), payload.GetFrameType(), payload.GetRawJson()),
            RunId:        payload.GetRunId(),
            FrameType:    payload.GetFrameType(),
            RawJson:      payload.GetRawJson(),
            ObservedAtMs: now.UnixMilli(),
        }
        return wrapRawFrame(entity), nil

    default:
        return nil, nil
    }
}
```

The wrappers produce both the timeline entity and the matching UI event:

```go
func wrapMessage(entity *clawv1.ClawMessageEntity) []ProjectedUpsert {
    return []ProjectedUpsert{{
        Entity: sessionstream.TimelineEntity{Kind: EntityClawMessage, Id: entity.GetMessageId(), Payload: entity},
        UIEvent: sessionstream.UIEvent{Name: UIClawMessageUpsert, Payload: &clawv1.ClawMessageUpsert{Message: entity}},
    }}
}
```

The sessionstream adapters are intentionally boring:

```go
func clawTimelineProjection(ctx context.Context, ev sessionstream.Event, _ *sessionstream.Session, view sessionstream.TimelineView) ([]sessionstream.TimelineEntity, error) {
    projected, err := ProjectClawEvent(ctx, ev, view, time.Now())
    if err != nil { return nil, err }
    entities := make([]sessionstream.TimelineEntity, 0, len(projected))
    for _, p := range projected { entities = append(entities, p.Entity) }
    return entities, nil
}

func clawUIProjection(ctx context.Context, ev sessionstream.Event, _ *sessionstream.Session, view sessionstream.TimelineView) ([]sessionstream.UIEvent, error) {
    projected, err := ProjectClawEvent(ctx, ev, view, time.Now())
    if err != nil { return nil, err }
    events := make([]sessionstream.UIEvent, 0, len(projected))
    for _, p := range projected { events = append(events, p.UIEvent) }
    return events, nil
}
```

Projection tests must assert that every timeline upsert has the expected matching UI upsert. This is especially important for text, thinking, and tool-output accumulation.

### 5.6 Backend Component Wiring

The following pseudocode shows how to wire everything together in the Go backend.

```go
func NewDashboardServer(opts ...Option) (*DashboardServer, error) {
    // 1. Create schema registry and register all claw types
    reg := sessionstream.NewSchemaRegistry()
    // Use constants from internal/dashboard/names.go in real code; string
    // literals here are illustrative only.
    // Commands
    reg.RegisterCommand("start_run", &clawv1.StartRunCommand{})
    reg.RegisterCommand("stop_run", &clawv1.StopRunCommand{})
    reg.RegisterCommand("abort_run", &clawv1.AbortRunCommand{})
    reg.RegisterCommand("get_run_state", &clawv1.GetRunStateCommand{})
    // Events
    reg.RegisterEvent("ClawRunCreated", &clawv1.ClawRunCreated{})
    reg.RegisterEvent("ClawRunStatusChanged", &clawv1.ClawRunStatusChanged{})
    reg.RegisterEvent("ClawAgentStarted", &clawv1.ClawAgentStarted{})
    reg.RegisterEvent("ClawAgentEnded", &clawv1.ClawAgentEnded{})
    reg.RegisterEvent("ClawAgentTextDelta", &clawv1.ClawAgentTextDelta{})
    reg.RegisterEvent("ClawAgentTextFinished", &clawv1.ClawAgentTextFinished{})
    reg.RegisterEvent("ClawAgentThinkingDelta", &clawv1.ClawAgentThinkingDelta{})
    reg.RegisterEvent("ClawToolExecutionStarted", &clawv1.ClawToolExecutionStarted{})
    reg.RegisterEvent("ClawToolExecutionUpdate", &clawv1.ClawToolExecutionUpdate{})
    reg.RegisterEvent("ClawToolExecutionFinished", &clawv1.ClawToolExecutionFinished{})
    reg.RegisterEvent("ClawBashExecution", &clawv1.ClawBashExecution{})
    reg.RegisterEvent("ClawProcessOutput", &clawv1.ClawProcessOutput{})
    reg.RegisterEvent("ClawRawFrameEvent", &clawv1.ClawRawFrameEvent{})
    // UI Events wrap projected entities.
    reg.RegisterUIEvent("ClawRunUpsert", &clawv1.ClawRunUpsert{})
    reg.RegisterUIEvent("ClawMessageUpsert", &clawv1.ClawMessageUpsert{})
    reg.RegisterUIEvent("ClawToolExecutionUpsert", &clawv1.ClawToolExecutionUpsert{})
    reg.RegisterUIEvent("ClawBashExecutionUpsert", &clawv1.ClawBashExecutionUpsert{})
    reg.RegisterUIEvent("ClawThinkingUpsert", &clawv1.ClawThinkingUpsert{})
    reg.RegisterUIEvent("ClawRawFrameUpsert", &clawv1.ClawRawFrameUpsert{})
    reg.RegisterUIEvent("ClawRunListChanged", &clawv1.ClawRunListChanged{})
    // Entities
    reg.RegisterTimelineEntity("ClawRun", &clawv1.ClawRunEntity{})
    reg.RegisterTimelineEntity("ClawMessage", &clawv1.ClawMessageEntity{})
    reg.RegisterTimelineEntity("ClawToolExecution", &clawv1.ClawToolExecutionEntity{})
    reg.RegisterTimelineEntity("ClawBashExecution", &clawv1.ClawBashExecutionEntity{})
    reg.RegisterTimelineEntity("ClawThinking", &clawv1.ClawThinkingEntity{})
    reg.RegisterTimelineEntity("ClawRawFrame", &clawv1.ClawRawFrameEntity{})

    // 2. Open SQLite hydration store
    store, err := storesqlite.New(dsn, reg) // or NewInMemory for dev
    if err != nil { return nil, err }

    // 3. Create WebSocket transport (also serves as UIFanout)
    snapshotProvider := &hydrationSnapshotProvider{store: store}
    ws, err := wstransport.NewServer(snapshotProvider)
    if err != nil { return nil, err }

    // 4. Create Hub
    hub, err := sessionstream.NewHub(
        sessionstream.WithSchemaRegistry(reg),
        sessionstream.WithHydrationStore(store),
        sessionstream.WithUIFanout(ws),
    )
    if err != nil { return nil, err }

    // 5. Register projections
    hub.RegisterUIProjection(sessionstream.UIProjectionFunc(clawUIProjection))
    hub.RegisterTimelineProjection(sessionstream.TimelineProjectionFunc(clawTimelineProjection))

    // 6. Register command handlers
    hub.RegisterCommand("start_run", func(ctx context.Context, cmd sessionstream.Command, sess *sessionstream.Session, pub sessionstream.EventPublisher) error {
        // Validate, dual-write legacy run row, publish ClawRunCreated, then
        // start goroutine that reads RPC frames and publishes typed events.
        go runRPCLoop(ctx, cmd.SessionId, cmd.Payload.(*clawv1.StartRunCommand), pub)
        return nil
    })

    return &DashboardServer{hub: hub, ws: ws, store: store}, nil
}
```

#### 5.6.1 HTTP Routes

```go
func (s *DashboardServer) Handler() http.Handler {
    mux := http.NewServeMux()
    // Canonical session API (mirrors pinocchio pattern)
    mux.HandleFunc("POST /api/dashboard/sessions", s.HandleCreateSession)
    mux.HandleFunc("POST /api/dashboard/sessions/{sessionId}/messages", s.HandleSubmitMessage)
    mux.HandleFunc("GET /api/dashboard/sessions/{sessionId}", s.HandleSessionSnapshot)
    mux.HandleFunc("GET /api/dashboard/ws", s.ws.ServeHTTP)
    // Backward-compat run API
    mux.HandleFunc("POST /v1/runs", s.HandleStartRun)
    mux.HandleFunc("GET /v1/runs", s.HandleListRuns)
    mux.HandleFunc("GET /v1/runs/{id}", s.HandleGetRun)
    // Static SPA
    mux.Handle("/", http.FileServer(http.FS(staticFS)))
    return mux
}
```

### 5.7 Frontend Architecture

#### 5.7.1 Project Structure

```
web/
├── package.json
├── tsconfig.json
├── vite.config.ts
├── biome.json
├── .storybook/
│   ├── main.ts
│   └── preview.ts
├── index.html
├── public/
│   └── app-config.js         # runtime config from Go backend
├── src/
│   ├── main.tsx               # React root
│   ├── App.tsx                # DesktopShell layout
│   ├── config/
│   │   └── runtimeConfig.ts   # reads window.__CLAW_DASHBOARD_CONFIG__
│   ├── pb/
│   │   └── proto/claw/dashboard/v1/
│   │       └── dashboard_pb.ts # generated TS protobuf types
│   ├── ws/
│   │   ├── wsManager.ts        # adapted from os-chat WsManager
│   │   └── protocol.ts         # frame encoding/decoding
│   ├── store/
│   │   ├── store.ts            # configureStore
│   │   ├── timelineSlice.ts    # entity upsert/rekey/delete
│   │   ├── dashboardSessionSlice.ts # connection, active session
│   │   ├── runsApi.ts          # RTK Query for /api/dashboard/sessions
│   │   └── hooks.ts            # useAppDispatch, useAppSelector
│   ├── components/
│   │   ├── DashboardShell.tsx          # main desktop layout
│   │   ├── RunListPanel.tsx           # sidebar with run list
│   │   ├── RunDetailPanel.tsx         # main panel showing one run
│   │   ├── StreamingMessageView.tsx   # renders ClawMessageEntity with streaming
│   │   ├── ToolExecutionCard.tsx      # renders ClawToolExecutionEntity
│   │   ├── BashExecutionCard.tsx       # renders ClawBashExecutionEntity
│   │   ├── ThinkingBlock.tsx          # renders ClawThinkingEntity
│   │   ├── RunStatusBar.tsx           # shows run status, duration
│   │   ├── PromptInput.tsx            # textarea + submit button
│   │   └── StartRunForm.tsx           # form to configure and start a run
│   ├── stories/
│   │   ├── DashboardShell.stories.tsx
│   │   ├── StreamingMessageView.stories.tsx
│   │   ├── ToolExecutionCard.stories.tsx
│   │   ├── BashExecutionCard.stories.tsx
│   │   ├── ThinkingBlock.stories.tsx
│   │   ├── RunListPanel.stories.tsx
│   │   └── RunDetailPanel.stories.tsx
│   └── renderers/
│       ├── messageRenderer.ts   # maps entity kind → React component
│       └── entityRenderer.ts    # registry of kind → component
```

#### 5.7.2 Key Frontend Components

**DashboardShell** — the top-level component using os-core's DesktopShell:

```tsx
// pseudocode
import { DesktopShell } from '@go-go-golems/os-core/desktop-react';
import { RunListPanel } from './RunListPanel';
import { RunDetailPanel } from './RunDetailPanel';

export function DashboardShell() {
  return (
    <DesktopShell
      menuBar={
        <Menu>
          <MenuItem label="File">
            <MenuButton label="New Run" onClick={handleNewRun} />
          </MenuItem>
          <MenuItem label="View">
            <MenuButton label="Debug" onClick={handleToggleDebug} />
          </MenuItem>
        </Menu>
      }
    >
      <DesktopShell.Window title="Agent Runs" width={280}>
        <RunListPanel />
      </DesktopShell.Window>
      <DesktopShell.Window title="Run Detail" width={720}>
        <RunDetailPanel />
      </DesktopShell.Window>
    </DesktopShell>
  );
}
```

**StreamingMessageView** — renders a `ClawMessageEntity` with streaming cursor:

```tsx
// pseudocode
import { useTimelineEntity } from '../store/hooks';

export function StreamingMessageView({ messageId }: { messageId: string }) {
  const entity = useTimelineEntity('ClawMessage', messageId);
  if (!entity) return null;

  return (
    <div data-part="card" className="message-card">
      <div data-part="card-title" className="role-label">
        {entity.role}
      </div>
      <div data-part="card-body" className="message-content">
        <Markdown>{entity.text}</Markdown>
        {entity.streaming && <span className="cursor-blink">▊</span>}
      </div>
    </div>
  );
}
```

**ToolExecutionCard** — renders a `ClawToolExecutionEntity`:

```tsx
// pseudocode
import { DisclosureTriangle, Btn } from '@go-go-golems/os-core';
import { useTimelineEntity } from '../store/hooks';

export function ToolExecutionCard({ toolCallId }: { toolCallId: string }) {
  const entity = useTimelineEntity('ClawToolExecution', toolCallId);
  if (!entity) return null;

  return (
    <div data-part="card" className="tool-card">
      <div data-part="card-title">
        <DisclosureTriangle>
          <span className="tool-name">{entity.toolName}</span>
          <span className="tool-status">{entity.status}</span>
        </DisclosureTriangle>
      </div>
      <DisclosureTriangle.Content>
        <div data-part="card-body">
          <div className="tool-input">
            <pre>{entity.input}</pre>
          </div>
          {entity.result && (
            <div className="tool-result">
              <pre>{entity.result}</pre>
            </div>
          )}
        </div>
      </DisclosureTriangle.Content>
    </div>
  );
}
```

#### 5.7.3 RTK Query Setup

```ts
// store/runsApi.ts (pseudocode)
import { createApi, fetchBaseQuery } from '@reduxjs/toolkit/query/react';

export const runsApi = createApi({
  reducerPath: 'runsApi',
  baseQuery: fetchBaseQuery({ baseUrl: '/api/dashboard' }),
  tagTypes: ['Session', 'Run'],
  endpoints: (builder) => ({
    createSession: builder.mutation<CreateSessionResponse, CreateSessionRequest>({
      query: (body) => ({ url: '/sessions', method: 'POST', body }),
      invalidates: [{ type: 'Session', id: 'LIST' }],
    }),
    getSession: builder.query<SessionSnapshotResponse, string>({
      query: (id) => `/sessions/${id}`,
      providesTags: (result, err, id) => [{ type: 'Session', id }],
    }),
    submitMessage: builder.mutation<SubmitMessageResponse, { sessionId: string; prompt: string }>({
      query: ({ sessionId, prompt }) => ({
        url: `/sessions/${sessionId}/messages`,
        method: 'POST',
        body: { prompt },
      }),
    }),
    // Legacy run endpoints (backward compat)
    startRun: builder.mutation<RunResponse, StartRunRequest>({
      query: (body) => ({ url: '/v1/runs', method: 'POST', body }),
      invalidates: [{ type: 'Run', id: 'LIST' }],
    }),
    listRuns: builder.query<RunsResponse, void>({
      query: () => '/v1/runs',
      providesTags: (result) =>
        result?.runs?.map(({ id }) => ({ type: 'Run', id })) ?? [],
    }),
  }),
});
```

#### 5.7.4 WebSocket Manager (Adapted from os-chat)

The os-chat `WsManager` provides the core pattern. For the claw dashboard, we adapt it as follows:

```ts
// ws/wsManager.ts (adapted from os-chat)
// Key changes:
// 1. URL is /api/dashboard/ws instead of /api/chat/ws
// 2. Frame protocol is the same sessionstream protocol
// 3. UI event names are claw-specific entity wrappers (ClawRunUpsert,
//    ClawMessageUpsert, ClawToolExecutionUpsert, etc.)
// 4. Entity deserialization uses claw protobuf types

export class ClawWsManager {
  private ws: WebSocket | null = null;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  connect(args: ConnectArgs): void {
    const url = buildWebSocketURL({ basePrefix: args.basePrefix });
    this.ws = new WebSocket(url);
    this.ws.onopen = () => {
      args.onStatus?.('connected');
      if (args.sessionId) {
        this.sendSubscribe(args.sessionId);
      }
    };
    this.ws.onmessage = (event) => {
      const frame = parseServerFrame(event.data);
      this.handleFrame(frame, args.dispatch);
    };
    this.ws.onclose = () => {
      args.onStatus?.('disconnected');
      this.scheduleReconnect(args);
    };
  }

  sendSubscribe(sessionId: string): void {
    this.ws?.send(JSON.stringify({
      type: 'subscribe',
      sessionId,
      sinceOrdinal: '0',
    }));
  }

  private handleFrame(frame: CanonicalFrame, dispatch: Dispatch) {
    switch (frame.type) {
      case 'snapshot':
        // Reset timeline, upsert all snapshot entities
        dispatch(clearTimeline());
        for (const entity of frame.entities) {
          dispatch(upsertEntity(mapSnapshotEntity(entity)));
        }
        break;
      case 'ui-event':
        dispatch(handleUIEvent(frame.name, frame.payload));
        break;
    }
  }

  private handleUIEvent(name: string, payload: unknown, dispatch: Dispatch) {
    // UI events wrap full entity payloads, so live updates and snapshots both
    // reduce through upsertEntity(kind/id/props). Do not maintain a separate
    // "delta reducer" for text; the backend projector owns accumulation.
    switch (name) {
      case 'ClawRunUpsert':
        dispatch(upsertEntity(mapRunUpsert(payload)));
        break;
      case 'ClawMessageUpsert':
        dispatch(upsertEntity(mapMessageUpsert(payload)));
        break;
      case 'ClawToolExecutionUpsert':
        dispatch(upsertEntity(mapToolExecutionUpsert(payload)));
        break;
      case 'ClawBashExecutionUpsert':
        dispatch(upsertEntity(mapBashExecutionUpsert(payload)));
        break;
      case 'ClawThinkingUpsert':
        dispatch(upsertEntity(mapThinkingUpsert(payload)));
        break;
      case 'ClawRawFrameUpsert':
        dispatch(upsertEntity(mapRawFrameUpsert(payload)));
        break;
      case 'ClawRunListChanged':
        dispatch(replaceRunList(mapRunListChanged(payload)));
        break;
    }
  }
}
```

#### 5.7.5 Timeline Slice (Reused from os-chat Pattern)

The `timelineSlice` from os-chat already implements the entity store pattern we need. We reuse it directly:

```ts
// store/timelineSlice.ts — reuse os-chat's timelineSlice pattern
// State shape: { byId: Record<string, TimelineEntity>, order: string[] }
// Actions: upsertEntity, rekeyEntity, deleteEntity, clear
// Entity shape: { id, kind, createdAt, updatedAt, version, props }
// where props contains the protobuf JSON payload

export type TimelineEntity = {
  id: string;
  kind: string;
  createdAt: number;
  updatedAt?: number;
  version?: number;
  props: any; // Protobuf JSON payload
};
```

The entity kind determines which React component renders it:

```ts
// renderers/entityRenderer.ts
const entityKindToComponent: Record<string, React.ComponentType<{entity: TimelineEntity}>> = {
  ClawRun: RunStatusBar,
  ClawMessage: StreamingMessageView,
  ClawToolExecution: ToolExecutionCard,
  ClawBashExecution: BashExecutionCard,
  ClawThinking: ThinkingBlock,
};

export function EntityRenderer({ entity }: { entity: TimelineEntity }) {
  const Component = entityKindToComponent[entity.kind] ?? FallbackEntity;
  return <Component entity={entity} />;
}
```

#### 5.7.6 Storybook Configuration

```ts
// .storybook/main.ts
import type { StorybookConfig } from '@storybook/react-vite';

const config: StorybookConfig = {
  stories: ['../src/**/*.stories.tsx'],
  addons: ['@storybook/addon-essentials'],
  framework: { name: '@storybook/react-vite', options: {} },
};
export default config;

// .storybook/preview.ts
import '@go-go-golems/os-core/theme/modern.css';
import { HyperCardTheme } from '@go-go-golems/os-core';

export const decorators = [
  (Story) => (
    <HyperCardTheme theme="modern">
      <Story />
    </HyperCardTheme>
  ),
];
```

Each component has a story that renders it with mock entity data:

```tsx
// stories/ToolExecutionCard.stories.tsx
import type { Meta, StoryObj } from '@storybook/react';
import { ToolExecutionCard } from '../components/ToolExecutionCard';

const meta: Meta<typeof ToolExecutionCard> = {
  title: 'Dashboard/ToolExecutionCard',
  component: ToolExecutionCard,
};
export default meta;

export const Executing: StoryObj = {
  args: {
    entity: {
      id: 'tool-1',
      kind: 'ClawToolExecution',
      props: {
        toolCallId: 'tool-1',
        toolName: 'bash',
        input: 'ls -la /data',
        status: 'executing',
        startedAtMs: Date.now(),
      },
    },
  },
};

export const Completed: StoryObj = {
  args: {
    entity: {
      id: 'tool-2',
      kind: 'ClawToolExecution',
      props: {
        toolCallId: 'tool-2',
        toolName: 'bash',
        input: 'cat /data/input.db | head -5',
        result: 'id  name  value\n1   foo   100\n2   bar   200',
        status: 'completed',
        startedAtMs: Date.now() - 5000,
        finishedAtMs: Date.now(),
        durationMs: 5000,
      },
    },
  },
};
```

---

## 6. Protobuf Code Generation

### 6.1 Buf Configuration

We use buf for proto compilation and code generation.

```yaml
# buf.yaml
version: v2
modules:
  - path: proto
    name: buf.build/go-go-golems/claw-agent-runtime
lint:
  use:
    - STANDARD
breaking:
  use:
    - FILE
```

```yaml
# buf.gen.yaml
version: v2
managed:
  enabled: true
  override:
    - file_option: go_package_prefix
      value: github.com/go-go-golems/claw-agent-runtime/internal/pb
plugins:
  - remote: buf.build/protocolbuffers/go
    out: internal/pb
    opt: paths=source_relative
  - remote: buf.build/bufbuild/es
    out: web/src/pb
    opt: target=ts
```

### 6.2 Generated Artifacts

After `buf generate`:

-   **Go**: `internal/pb/claw/dashboard/v1/dashboard.pb.go` — used by the backend for typed event handling.
-   **TypeScript**: `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts` — used by the frontend for typed entity deserialization.

The TypeScript generated code uses `@bufbuild/protobuf` (the new protobuf-js library, not the legacy `google-protobuf`). Each message class has `fromJson`, `toJson`, `toBinary`, `fromBinary` methods.

### 6.3 How the Frontend Uses Generated Types

```ts
import { ClawMessageEntity } from '../pb/proto/claw/dashboard/v1/dashboard_pb';

function mapSnapshotEntity(raw: SnapshotEntityFrame): TimelineEntity {
  const kind = raw.kind as string;
  const payload = raw.payload as Record<string, unknown>;
  switch (kind) {
    case 'ClawMessage': {
      const msg = ClawMessageEntity.fromJson(payload);
      return {
        id: msg.messageId,
        kind: 'ClawMessage',
        props: msg.toJson(),
      };
    }
    case 'ClawToolExecution': {
      const tool = ClawToolExecutionEntity.fromJson(payload);
      return {
        id: tool.toolCallId,
        kind: 'ClawToolExecution',
        props: tool.toJson(),
      };
    }
    // ... etc
  }
}
```

---

## 7. Phased Implementation Plan

### Phase 1: Protobuf Schema and Code Generation (1-2 days)

**Goal:** Define the protobuf schema and generate Go + TypeScript code.

Steps:

1.  Create `proto/claw/dashboard/v1/dashboard.proto` with the schema from section 5.3.
2.  Add `buf.yaml` and `buf.gen.yaml` at the repo root.
3.  Run `buf generate` and verify Go and TypeScript outputs.
4.  Add `internal/pb/` to `.gitignore` if generated, or commit the generated files (project preference).
5.  Add a `go:generate` directive in `internal/pb/generate.go`.

Files created/modified:

-   `proto/claw/dashboard/v1/dashboard.proto` (new)
-   `buf.yaml` (new)
-   `buf.gen.yaml` (new)
-   `internal/pb/claw/dashboard/v1/dashboard.pb.go` (generated)

### Phase 2: Sessionstream Hub Integration (2-3 days)

**Goal:** Wire the sessionstream Hub into the Go backend, replacing the direct SQLite writes in the RPC loop.

Steps:

1.  Add `github.com/go-go-golems/sessionstream` to `go.mod`.
2.  Create `internal/dashboard/schema.go` — registers all claw command/event/UI event/entity types.
3.  Create `internal/dashboard/projections.go` — UI and timeline projection functions.
4.  Create `internal/dashboard/commands.go` — command handlers for `start_run`, `stop_run`, `abort_run`.
5.  Create `internal/dashboard/bridge.go` — the RPC bridge that reads pi frames and publishes events to the Hub.
6.  Create `internal/dashboard/server.go` — the dashboard server that creates the Hub, hydration store, WebSocket transport, and mounts HTTP routes.
7.  Migrate `internal/runtime/runtime.go` to call `Hub.Submit` instead of direct `store.AddEvent`/`store.AddMessage`.
8.  Add SQLite hydration store initialization (reusing sessionstream's SQLite implementation).
9.  Wire the WebSocket handler at `GET /api/dashboard/ws`.
10. Add REST endpoints: `POST /api/dashboard/sessions`, `GET /api/dashboard/sessions/{id}`, `POST /api/dashboard/sessions/{id}/messages`.

Files created/modified:

-   `go.mod` (updated with sessionstream dependency)
-   `internal/dashboard/schema.go` (new)
-   `internal/dashboard/projections.go` (new)
-   `internal/dashboard/commands.go` (new)
-   `internal/dashboard/bridge.go` (new)
-   `internal/dashboard/server.go` (new)
-   `internal/runtime/runtime.go` (modified to use Hub)
-   `internal/api/server.go` (modified to mount dashboard routes)
-   `internal/commands/root.go` (modified to wire dashboard server)

### Phase 3: React SPA Skeleton (2-3 days)

**Goal:** Set up the React project with os-core, RTK, and the basic shell.

Steps:

1.  Create `web/` directory with Vite + React + TypeScript setup.
2.  Add dependencies: `@go-go-golems/os-core`, `@reduxjs/toolkit`, `react-redux`, `@bufbuild/protobuf`.
3.  Configure Vite proxy for `/api/*` and `/ws` in development.
4.  Create the Redux store with `timelineSlice`, `dashboardSessionSlice`, and `runsApi`.
5.  Create `App.tsx` with `DesktopShell` layout.
6.  Create `DashboardShell` component with sidebar (run list) and main panel (run detail).
7.  Create `PromptInput` and `StartRunForm` components.
8.  Implement `wsManager.ts` (adapted from os-chat).
9.  Implement `protocol.ts` (frame parsing, same as pinocchio's).
10. Wire WebSocket connection on session creation.
11. Serve the SPA from Go via `//go:embed web/dist`.

Files created:

-   `web/package.json` (new)
-   `web/vite.config.ts` (new)
-   `web/tsconfig.json` (new)
-   `web/index.html` (new)
-   `web/src/main.tsx` (new)
-   `web/src/App.tsx` (new)
-   `web/src/store/store.ts` (new)
-   `web/src/store/timelineSlice.ts` (new)
-   `web/src/store/dashboardSessionSlice.ts` (new)
-   `web/src/store/runsApi.ts` (new)
-   `web/src/ws/wsManager.ts` (new)
-   `web/src/ws/protocol.ts` (new)
-   `web/src/components/DashboardShell.tsx` (new)
-   `web/src/components/RunListPanel.tsx` (new)
-   `web/src/components/RunDetailPanel.tsx` (new)
-   `web/src/components/PromptInput.tsx` (new)
-   `web/src/components/StartRunForm.tsx` (new)

### Phase 4: Streaming Components and Storybook (2-3 days)

**Goal:** Build the entity-rendering components with Storybook stories.

Steps:

1.  Set up Storybook with `@storybook/react-vite`.
2.  Create `StreamingMessageView` component with markdown rendering and streaming cursor.
3.  Create `ToolExecutionCard` component with disclosure triangle, input preview, result display.
4.  Create `BashExecutionCard` component with command highlighting and scrollable output.
5.  Create `ThinkingBlock` component with collapsible thinking text.
6.  Create `RunStatusBar` component with progress, duration, status badge.
7.  Create `EntityRenderer` that maps entity kind to component.
8.  Wire `RunDetailPanel` to render the timeline entity list via `EntityRenderer`.
9.  Write stories for all components with mock entity data.
10. Verify story rendering and interactions.

Files created:

-   `web/.storybook/main.ts` (new)
-   `web/.storybook/preview.ts` (new)
-   `web/src/components/StreamingMessageView.tsx` (new)
-   `web/src/components/ToolExecutionCard.tsx` (new)
-   `web/src/components/BashExecutionCard.tsx` (new)
-   `web/src/components/ThinkingBlock.tsx` (new)
-   `web/src/components/RunStatusBar.tsx` (new)
-   `web/src/renderers/entityRenderer.ts` (new)
-   `web/src/stories/*.stories.tsx` (new)

### Phase 5: End-to-End Integration and Polish (2-3 days)

**Goal:** Make the full pipeline work end-to-end: start a run, see live streaming, view completed runs.

Steps:

1.  Test the complete flow: `POST /api/dashboard/sessions` → WebSocket subscribe → pi RPC start → live events → completion.
2.  Test snapshot/reconnect: reload page, get snapshot, continue receiving events.
3.  Test multiple concurrent runs (multiple sessions).
4.  Test error cases: pi exits with error, tool execution fails, WebSocket disconnects.
5.  Add `go:embed` for the built SPA assets.
6.  Remove the inline HTML/JS from `internal/api/server.go`.
7.  Add proper CORS and origin policies for production.
8.  Performance testing: ensure entity upserts don't cause React re-render storms (use `useTimelineEntity` with shallow comparison).
9.  Add keyboard shortcuts and accessibility attributes.
10. Write integration tests for the backend.

---

## 8. Testing and Validation Strategy

### 8.1 Backend Unit Tests

-   **Schema registration test:** Verify all commands, events, UI events, and entities are registered and type-safe.
-   **Projection tests:** For each event type, verify that the UI projection produces the correct UI events and the timeline projection produces the correct entity upserts. Use `UIProjectionFunc` and `TimelineProjectionFunc` wrappers with mock `TimelineView`.
-   **Command handler tests:** Verify `start_run` creates the pi subprocess, dual-writes the legacy run row, and publishes `ClawRunCreated` plus `ClawRunStatusChanged`. Verify `stop_run` and `abort_run` terminate or cancel the subprocess according to their semantics.
-   **Hydration store tests:** Verify entity upsert, snapshot, cursor, and replay using the in-memory SQLite store.

### 8.2 WebSocket Protocol Tests

-   **Connection test:** Connect, receive `hello`, send `subscribe`, receive `subscribed` + `snapshot`.
-   **UI event delivery test:** Start a run, verify `ui-event` frames arrive for each projected event.
-   **Reconnect test:** Disconnect, reconnect, subscribe, receive snapshot at current cursor.

### 8.3 Frontend Tests

-   **Timeline slice tests:** Verify `upsertEntity` merges correctly, `rekeyEntity` moves entity IDs, version-aware merge.
-   **Component tests (Vitest + Testing Library):** Render each component with mock entity data, verify correct DOM output.
-   **Storybook interaction tests:** Click disclosure triangles, verify expanded/collapsed state.

### 8.4 End-to-End Tests

-   Start the Go server, open the browser, create a session, start a run with `no_docker` mode, verify live streaming in the UI.

---

## 9. Risks, Alternatives, and Open Questions

### 9.1 Risks

1.  **Pi RPC frame format instability:** The pi agent's JSONL output format is not formally versioned. If the frame types or content structure change, our mapping layer breaks. **Mitigation:** The `ClawRawFrameEvent` catch-all preserves all frames we don't explicitly model. We should also add a version sniff in the RPC bridge.

2.  **Entity upsert performance with rapid deltas:** A fast agent producing many `message_update` frames per second could cause rapid Redux state updates. **Mitigation:** Throttle UI updates (e.g., batch UI events every 50ms). The sessionstream WebSocket transport already has a 128-frame send buffer.

3.  **Hydration store SQLite write contention:** If the pi subprocess and the snapshot/REST endpoints contend on the same SQLite file, we could see busy_timeout delays. **Mitigation:** Use WAL mode (already the default in sessionstream's SQLite store). For high-throughput scenarios, consider the Watermill Redis bus path.

4.  **os-core / os-chat package version drift:** If os-core or os-chat releases breaking changes, the dashboard frontend may need updates. **Mitigation:** Pin exact versions in `web/package.json` and test upgrades explicitly.

### 9.2 Alternatives Considered

1.  **SSE (Server-Sent Events) instead of WebSocket:** Simpler to implement but unidirectional (server→client only). Subscribe/unsubscribe would need a separate REST call. **Decision:** Use WebSocket for full-duplex capability and consistency with the sessionstream reference transport.

2.  **Flat event log without projections:** Just send raw pi frames to the browser and let the frontend reconstruct state. **Decision:** Projections are the core value of sessionstream — they keep the frontend simple and the backend authoritative. The frontend should not have to understand pi frame parsing.

3.  **Connect-RPC or gRPC-Web instead of protobuf-over-WebSocket:** Would give stronger typing and bi-directional streaming. **Decision:** Too much infrastructure for v1. The JSON-over-WebSocket protocol is proven in pinocchio and gec-rag. Can migrate later if needed.

4.  **No os-core dependency:** Build the UI with plain React and MUI or similar. **Decision:** os-core provides the desktop shell, widget library, and theming infrastructure that matches the go-go-golems design language. It would be more work to replicate.

### 9.3 Open Questions

1.  **Should we model the pi `compaction_start`/`compaction_end` frames as explicit events?** Currently they go to `ClawRawFrameEvent`. If the dashboard needs to show compaction progress, we should add `ClawCompactionStarted`/`ClawCompactionFinished` events.

2.  **How deep should reconnect replay be?** The current sessionstream WebSocket transport sends snapshots but does not replay missed UI events despite accepting `sinceOrdinal`. For V1, rely on snapshot state. If strict audit replay is needed, add a REST replay endpoint (`GET /api/dashboard/sessions/{id}/events?after=...`) or extend the WS transport explicitly.

3.  **Should command ingress move over WebSocket?** V1 keeps start/stop/abort/get-state commands on REST/RTK Query. WebSocket command ingress would require extending `transport/ws` beyond subscribe/unsubscribe and should be a separate design.

4.  **How much os-chat should be imported vs. copied/adapted?** os-chat has good `WsManager`, `ConversationManager`, and timeline patterns, but the claw dashboard is not a chat app. For V1, copy/adapt the small runtime patterns and depend directly on os-core; import os-chat only if its package API is stable enough for reuse.

5.  **How should the dashboard handle the `agent_end` messages array?** Currently, `agent_end` contains a full `messages` array that is the complete transcript. Use it to finalize entity state and optionally validate that streaming projections match the final state.

6.  **Should we add a JavaScript SEM reducer runtime (like pinocchio's `--timeline-js-script`)?** This would allow runtime customization of projections without recompiling the Go binary. For v1, skip this. Phase 2 candidate.

---

## 10. References

### 10.1 Key Files in This Repository

| Path | Description |
|------|-------------|
| `internal/runtime/runtime.go` | Current pi RPC runtime service, `StartRun`, `executeRPC` |
| `internal/runtime/rpc_mapping.go` | Current frame-to-message mapping (lossy) |
| `internal/pi/rpc_client.go` | Pi RPC subprocess client |
| `internal/pi/jsonl.go` | JSONL frame reading/writing |
| `internal/pi/rpc_types.go` | Pi RPC frame and command types |
| `internal/api/server.go` | Current HTTP API server (inline HTML/JS) |
| `internal/store/store.go` | Current SQLite store (runs, events, messages, rpc_events) |
| `internal/session/ingest.go` | Pi session JSONL ingestion |
| `internal/commands/root.go` | CLI entry point |

### 10.2 Key Files in Sessionstream

| Path | Description |
|------|-------------|
| `sessionstream/pkg/sessionstream/hub.go` | Hub (entrypoint, submit, project, apply) |
| `sessionstream/pkg/sessionstream/types.go` | SessionId, Command, Event, Session |
| `sessionstream/pkg/sessionstream/schema.go` | SchemaRegistry (protobuf type registry) |
| `sessionstream/pkg/sessionstream/bus.go` | Watermill event bus integration |
| `sessionstream/pkg/sessionstream/handler.go` | CommandHandler, EventPublisher interfaces |
| `sessionstream/pkg/sessionstream/projection.go` | UIProjection, TimelineProjection, UIEvent, TimelineEntity |
| `sessionstream/pkg/sessionstream/fanout.go` | UIFanout interface |
| `sessionstream/pkg/sessionstream/consumer.go` | Event bus consumer |
| `sessionstream/pkg/sessionstream/hydration.go` | HydrationStore, EventStore, Snapshot interfaces |
| `sessionstream/pkg/sessionstream/hydration/sqlite/store.go` | SQLite hydration store implementation |
| `sessionstream/pkg/sessionstream/transport/ws/server.go` | WebSocket transport server |
| `sessionstream/pkg/sessionstream/ordinals.go` | Ordinal assignment |
| `sessionstream/pkg/sessionstream/session_registry.go` | Session metadata factory and registry |
| `sessionstream/pkg/sessionstream/command_registry.go` | Command name → handler registry |

### 10.3 Key Files in Pinocchio (Reference)

| Path | Description |
|------|-------------|
| `pinocchio/cmd/web-chat/main.go` | Web-chat server entry point |
| `pinocchio/cmd/web-chat/app/server.go` | App server: Hub creation, schema registration, WebSocket mount |
| `pinocchio/pkg/chatapp/projections.go` | Chatapp UI and timeline projections |
| `pinocchio/pkg/chatapp/plugins/reasoning.go` | Reasoning plugin (thinking segments) |
| `pinocchio/pkg/chatapp/plugins/toolcall.go` | Tool call plugin |
| `pinocchio/cmd/web-chat/web/src/ws/protocol.ts` | WebSocket frame protocol |
| `pinocchio/cmd/web-chat/web/src/store/timelineSlice.ts` | Redux timeline entity slice |
| `pinocchio/proto/pinocchio/chatapp/v1/chat.proto` | Chatapp protobuf schema |

### 10.4 Key Files in GEC-RAG (Reference)

| Path | Description |
|------|-------------|
| `/home/manuel/code/gec/2026-03-16--gec-rag/proto/coinvault/widgets/v1/widgets.proto` | Domain-specific widget protobuf |
| `/home/manuel/code/gec/2026-03-16--gec-rag/internal/webchat/sessionstream_handlers.go` | Sessionstream HTTP handlers in coinvault |
| `/home/manuel/code/gec/2026-03-16--gec-rag/internal/projectionsem/runtime.go` | JS SEM reducer runtime for custom projections |

### 10.5 Key Files in os-core / os-chat (Reference)

| Path | Description |
|------|-------------|
| `go-go-os-frontend/packages/os-core/src/index.ts` | Barrel exports |
| `go-go-os-frontend/packages/os-core/src/parts.ts` | PARTS token map |
| `go-go-os-frontend/packages/os-core/src/types.ts` | ColumnConfig, FieldConfig, etc. |
| `go-go-os-frontend/packages/os-core/src/desktop/core/state/windowingSlice.ts` | Desktop windowing state |
| `go-go-os-frontend/packages/os-core/src/desktop/react/index.ts` | React desktop shell exports |
| `go-go-os-frontend/packages/os-core/src/components/widgets/DataTable.tsx` | Data table widget |
| `go-go-os-frontend/packages/os-core/src/components/widgets/FormView.tsx` | Form view widget |
| `go-go-os-frontend/packages/os-core/src/components/widgets/DisclosureTriangle.tsx` | Disclosure triangle |
| `go-go-os-frontend/packages/os-core/src/components/widgets/Btn.tsx` | Button widget |
| `go-go-os-frontend/packages/os-core/package.json` | Package definition (peer deps: RTK, React, React-Redux) |
| `go-go-os-frontend/packages/os-chat/src/chat/runtime/conversationManager.ts` | WebSocket conversation manager |
| `go-go-os-frontend/packages/os-chat/src/chat/ws/wsManager.ts` | WebSocket manager |
| `go-go-os-frontend/packages/os-chat/src/chat/state/timelineSlice.ts` | Timeline entity Redux slice |
| `go-go-os-frontend/packages/os-chat/src/chat/state/chatSessionSlice.ts` | Chat session state |

### 10.6 External References

-   [NPM: @go-go-golems/os-core](https://www.npmjs.com/package/@go-go-golems/os-core)
-   [Buf documentation](https://buf.build/docs)
-   [RTK Query documentation](https://redux-toolkit.js.org/rtk-query/overview)
-   [Storybook for React](https://storybook.js.org/docs/get-started/react-vite)
-   [@bufbuild/protobuf (protobuf-es)](https://github.com/bufbuild/protobuf-es)
-   [Watermill (Go event bus)](https://watermill.io/)
-   [protojson (Go protobuf JSON)](https://pkg.go.dev/google.golang.org/protobuf/encoding/protojson)
