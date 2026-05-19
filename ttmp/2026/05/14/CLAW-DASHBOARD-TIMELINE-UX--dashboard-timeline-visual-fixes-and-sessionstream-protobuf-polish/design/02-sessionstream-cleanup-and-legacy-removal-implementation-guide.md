---
Title: Sessionstream Cleanup and Legacy Removal Implementation Guide
Ticket: CLAW-DASHBOARD-TIMELINE-UX
Status: active
Topics:
    - dashboard
    - frontend
    - protobuf
    - sessionstream
    - ux
DocType: design
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/internal/webchat/sessionstream/sessionstream_server.go
      Note: Reference app wiring for generic sessionstream transport with app-specific auth
    - Path: ../../../../../../../pinocchio/cmd/web-chat/app/server.go
      Note: Reference app wiring for generic sessionstream transport
    - Path: ../../../../../../../sessionstream/pkg/sessionstream/transport/ws/server.go
      Note: Updated generic protobuf WebSocket transport Claw should use
    - Path: ../../../../../../../sessionstream/proto/sessionstream/v1/transport.proto
      Note: Generic sessionstream transport schema with ClientFrame/ServerFrame
    - Path: internal/api/dashboard.go
      Note: |-
        REST dashboard snapshot encoding must use real sessionstream snapshot/entity ordinals if retained
        Dashboard snapshots now encode real sessionstream ordinals and require configured dashboard service (commits ee2a829
    - Path: internal/api/server.go
      Note: |-
        Contains old inline polling UI and /v1/runs legacy REST routes targeted for removal
        Removed legacy polling API and inline UI (commit 0d1a44f)
    - Path: internal/commands/root.go
      Note: |-
        Serve command still exposes --disable-dashboard legacy-only mode targeted for removal
        Removed --disable-dashboard and made serve construct dashboard/preset services (commit 0d1a44f)
    - Path: internal/dashboard/service.go
      Note: |-
        Dashboard service should wire sessionstream/transport/ws.NewServer directly
        Implemented generic sessionstream websocket transport replacement (commit ee2a829)
    - Path: internal/dashboard/ws_proto.go
      Note: Claw-local protobuf WebSocket adapter to delete after switching to generic sessionstream transport
ExternalSources: []
Summary: Ruthless cleanup plan for replacing Claw's local WebSocket protobuf adapter and old runtime UI/API surfaces with the updated general-purpose sessionstream transport and one canonical dashboard path.
LastUpdated: 2026-05-14T17:55:00-04:00
WhatFor: Use this to remove Claw-local legacy adapters, old JSON/polling paths, and duplicated WebSocket/hydration code now that sessionstream provides the generic protobuf transport.
WhenToUse: Before implementing cleanup after updating the local sessionstream workspace or module version.
---



# Sessionstream Cleanup and Legacy Removal Implementation Guide

## Goal

This guide defines the cleanup work now that the local `sessionstream` workspace has a proper general-purpose protobuf WebSocket transport. The aim is to remove Claw-specific transport duplication and old compatibility surfaces rather than wrapping them or keeping parallel paths.

The desired end state is a single dashboard transport model:

```text
sessionstream generic library
  - protobuf ClientFrame / ServerFrame transport
  - Any-packed UI event and snapshot payloads
  - hydration store
  - snapshot entity ordinals
  - race-safe subscribe hydration buffering
  - transport observers

Claw application code
  - Claw schema registration
  - Claw commands/events/entities
  - pi RPC frame mapping
  - dashboard projections
  - preset materialization
  - HTTP route mounting
  - React mapping/rendering
```

Claw should not own a second WebSocket implementation. Claw should not preserve old dashboard `{ "type": ... }` frame compatibility. Claw should not keep the embedded polling UI or legacy runtime HTTP endpoints unless there is a current product requirement for them. The user explicitly does not want backwards compatibility or legacy wrappers for this cleanup.

## Current important fact: sessionstream has caught up

The latest local sessionstream now has the core transport features Claw previously implemented locally.

Relevant files in the local workspace:

```text
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/sessionstream/proto/sessionstream/v1/transport.proto
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/sessionstream/pkg/sessionstream/transport/ws/server.go
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/sessionstream/pkg/sessionstream/projection.go
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/sessionstream/pkg/sessionstream/hydration/sqlite/store.go
```

The shared transport now uses generated protobuf Go types:

```go
sessionstreamv1 "github.com/go-go-golems/sessionstream/pkg/sessionstream/pb/proto/sessionstream/v1"
```

It decodes client frames as generated `ClientFrame`:

```go
frame := &sessionstreamv1.ClientFrame{}
if err := unmarshalOpts.Unmarshal(raw, frame); err != nil {
    _ = s.sendFrame(c, newErrorFrame("bad_client_frame", err.Error(), ""))
    continue
}
```

It sends generated `ServerFrame` values:

```go
func newUIEventFrame(sid sessionstream.SessionId, ord uint64, event sessionstream.UIEvent) (*sessionstreamv1.ServerFrame, error) {
    payload, err := packAny(event.Payload)
    if err != nil {
        return nil, err
    }
    return &sessionstreamv1.ServerFrame{Frame: &sessionstreamv1.ServerFrame_UiEvent{UiEvent: &sessionstreamv1.UiEventFrame{
        SessionId:    string(sid),
        EventOrdinal: ord,
        Name:         event.Name,
        Payload:      payload,
    }}}, nil
}
```

It includes snapshot entity ordinals in the generic `TimelineEntity`:

```go
type TimelineEntity struct {
    Kind             string
    Id               string
    CreatedOrdinal   uint64
    LastEventOrdinal uint64
    Payload          proto.Message
    Tombstone        bool
}
```

It persists and returns ordinals from the SQLite hydration store:

```sql
sessionstream_entities(
  session_id,
  kind,
  entity_id,
  created_ordinal,
  last_event_ordinal,
  payload_json
)
```

It orders snapshots by timeline order rather than kind-only order:

```sql
ORDER BY created_ordinal ASC, last_event_ordinal ASC, kind ASC, entity_id ASC
```

It also buffers UI events during subscription hydration so the old snapshot/live race is no longer a reason to keep the Claw-local adapter.

## Comparison: web-chat and CoinVault pattern

The reusable pattern is already visible in Pinocchio web-chat and CoinVault.

### Pinocchio web-chat

Relevant file:

```text
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/pinocchio/cmd/web-chat/app/server.go
```

The server imports the generic transport:

```go
wstransport "github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws"
```

It wires app-specific schemas and projections into generic sessionstream:

```go
reg := sessionstream.NewSchemaRegistry()
if err := chatapp.RegisterSchemas(reg, s.chatPlugins...); err != nil {
    return nil, err
}

store, cleanup, err := newHydrationStore(s, reg)
provider := &hydrationSnapshotProvider{server: s}
ws, err := wstransport.NewServer(provider, wsOptions...)

hubOptions := []sessionstream.HubOption{
    sessionstream.WithSchemaRegistry(reg),
    sessionstream.WithHydrationStore(store),
    sessionstream.WithUIFanout(ws),
}
```

There is no app-specific `ws_proto.go`. The chat app owns chat schemas, runtime behavior, and projections. sessionstream owns transport.

### CoinVault

Relevant file:

```text
/home/manuel/workspaces/2026-05-13/coinvault-loop-analysis/2026-03-16--gec-rag/internal/webchat/sessionstream/sessionstream_server.go
```

CoinVault uses the same generic transport:

```go
wstransport "github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws"
```

It adds app-specific authorization at the snapshot provider boundary:

```go
type snapshotProvider struct {
    store      sessionstream.HydrationStore
    authorizer *ConversationAuthorizer
}

func (p snapshotProvider) Snapshot(ctx context.Context, sid sessionstream.SessionId) (sessionstream.Snapshot, error) {
    if p.authorizer != nil {
        if err := p.authorizer.Verify(ctx, string(sid)); err != nil {
            return sessionstream.Snapshot{}, err
        }
    }
    return p.store.Snapshot(ctx, sid, 0)
}
```

That is the correct extension point: the application can authorize snapshot reads without changing the generic transport.

## Cleanup principle

The cleanup principle is strict:

> If a code path exists only to support an old dashboard transport, old polling UI, old route family, or duplicate local transport behavior, delete it. Do not wrap it. Do not keep it as an option. Do not add compatibility shims.

There are still durable pieces that should remain:

- pi RPC JSON frames remain because that is the upstream pi protocol;
- runtime output SQLite may remain as run evidence and preset output storage;
- sessionstream hydration SQLite remains as the dashboard timeline store;
- protobuf JSON over WebSocket remains because that is the canonical transport encoding.

The cleanup target is not “all JSON.” The cleanup target is duplicate/legacy dashboard architecture.

## Target architecture for Claw

```mermaid
flowchart TD
  A[HTTP preset/start request] --> B[Claw dashboard service]
  B --> C[sessionstream Hub]
  C --> D[Claw command handler]
  D --> E[Claw runtime]
  E --> F[pi RPC JSONL]
  F --> G[Claw runtime observer]
  G --> H[Claw frame mapper]
  H --> C
  C --> I[Claw timeline/UI projections]
  I --> J[sessionstream SQLite hydration store]
  C --> K[sessionstream transport/ws Server]
  K --> L[React generated protobuf WS client]

  E --> M[per-run output.db]
  M --> N[runtime run-log tables]
  M --> O[preset result tables]

  style K fill:#dbeafe,stroke:#2563eb
  style J fill:#dcfce7,stroke:#16a34a
  style H fill:#fef9c3,stroke:#ca8a04
```

Only the blue transport box should be generic sessionstream. The Claw mapper and projections remain Claw-specific.

## Delete list

### Delete immediately after wiring generic transport

```text
internal/dashboard/ws_proto.go
internal/dashboard/ws_proto_test.go
```

Reason: these duplicate `sessionstream/pkg/sessionstream/transport/ws/server.go`.

Do not keep a type alias, wrapper, or compatibility adapter unless it adds a real Claw-specific concern such as authorization. Claw currently does not need one.

### Delete old embedded polling UI and `/v1/runs` HTTP routes

Current file:

```text
internal/api/server.go
```

Current legacy routes:

```go
mux.HandleFunc("GET /", s.ui)
mux.HandleFunc("GET /app.js", s.js)
mux.HandleFunc("POST /v1/runs", s.startRun)
mux.HandleFunc("GET /v1/runs", s.listRuns)
mux.HandleFunc("GET /v1/runs/{id}", s.getRun)
mux.HandleFunc("GET /v1/runs/{id}/events", s.events)
mux.HandleFunc("GET /v1/runs/{id}/messages", s.messages)
mux.HandleFunc("GET /v1/runs/{id}/rpc-events", s.rpcEvents)
```

Current embedded assets:

```go
const indexHTML = `...`
const appJS = `...`
```

Remove these if the Vite/React dashboard is now the only supported UI. The old UI polls runtime SQLite tables and is structurally incompatible with the new live sessionstream dashboard. Keeping it forces every future change to answer two questions: “does the streaming dashboard work?” and “does the old polling UI still work?” That is unnecessary complexity.

If a static production React bundle is served by Go, it should be served from the embedded build output, not from the old inline HTML/JS.

### Remove `--disable-dashboard`

Current file:

```text
internal/commands/root.go
```

Current setting:

```go
DisableDashboard bool `glazed:"disable-dashboard"`
```

Current flag text says:

```text
Disable dashboard sessionstream API/WebSocket routes and serve only legacy REST/UI endpoints
```

This flag exists to preserve the legacy-only mode. Remove it. The server should always construct the dashboard service. A failure to construct the dashboard should be a startup error, not a fallback to old routes.

### Remove dashboard-nil route behavior

Current API handlers often support:

```go
if s == nil || s.dashboard == nil {
    writeErrText(w, http.StatusServiceUnavailable, "dashboard service not initialized")
    return
}
```

Once dashboard is mandatory, most of this can go away. Prefer construction-time invariants:

```go
func New(rt *runtime.Service, dash *dashboard.Service, opts ...Option) (*Server, error) {
    if rt == nil { return nil, fmt.Errorf("runtime service is nil") }
    if dash == nil { return nil, fmt.Errorf("dashboard service is nil") }
    ...
}
```

If keeping an `api.Option` style, still fail in `New` or `Handler` construction when dashboard is missing. Do not preserve runtime-only API mode.

### Remove duplicate frontend API modules if unused

There appear to be two frontend dashboard API areas:

```text
web/src/api/dashboardApi.ts
web/src/services/dashboardApi.ts
```

The current app imports:

```text
web/src/services/dashboardApi.ts
```

Audit and delete the unused one. Do not keep both names. Keep one RTK Query service module as the canonical frontend REST layer.

### Remove old WebSocket protocol helpers if any remain

Claw should not normalize protobuf frames into old `{ type: "ui-event" }` envelopes. It should keep the generated transport model:

```ts
ServerFrame
ClientFrame
UiEventFrame
SnapshotFrame
```

Allowed:

- debug-only display strings;
- Redux actions named around UI events;
- raw pi RPC frame entities.

Not allowed:

- accepting legacy WS client subscribe frames;
- emitting legacy WS server frames;
- tests asserting `{ type: "ui-event" }` as the Claw dashboard wire protocol.

## Keep list

### Keep pi RPC JSON handling

Files:

```text
internal/pi/rpc_client.go
internal/pi/rpc_types.go
internal/dashboard/frame_mapper.go
```

Reason: pi RPC frames are the upstream execution protocol. They are not legacy dashboard transport.

### Keep runtime output DB if still needed for run evidence and preset results

Per-run `output.db` contains two categories:

```text
runtime run-log tables: runs, events, messages, rpc_events
preset result tables: findings, purchase_orders, stockout_risks, ...
```

The preset result tables are current product behavior. The runtime run-log tables are still useful evidence and debugging storage. Do not remove them in the same cleanup unless there is a replacement for post-run debugging and preset validation.

### Keep sessionstream hydration DB

Default path:

```text
.claw-runs/dashboard-sessionstream.db
```

This is the timeline/hydration store. It should be the dashboard’s canonical live and reconnect state.

### Keep REST preset APIs

Keep:

```text
GET  /api/dashboard/presets
GET  /api/dashboard/presets/{presetId}
POST /api/dashboard/presets/{presetId}/preview
POST /api/dashboard/presets/{presetId}/start
```

These are current product APIs. They use protobuf-backed preset schemas and are not old dashboard WS compatibility.

### Keep dashboard start API if the frontend still needs it

Keep or tighten:

```text
POST /api/dashboard/sessions
```

This starts ad-hoc dashboard runs. It is current functionality. It should submit `StartRunCommand` into the sessionstream Hub.

### Decide on REST snapshot endpoint

Current endpoint:

```text
GET /api/dashboard/sessions/{id}
```

This endpoint returns a custom JSON snapshot. It is useful for tests and debugging, but it duplicates WebSocket hydration. There are two acceptable choices:

1. **Delete it** if the frontend and tests can rely entirely on WS hydration and direct sessionstream DB/test helpers.
2. **Keep it as a debug/inspection endpoint** but update it to use real sessionstream ordinals and document it as non-transport HTTP inspection.

If kept, it must not use placeholder ordinals. Use:

```go
CreatedOrdinal:   fmt.Sprintf("%d", entity.CreatedOrdinal)
LastEventOrdinal: fmt.Sprintf("%d", entity.LastEventOrdinal)
```

and:

```go
SnapshotOrdinal: fmt.Sprintf("%d", snap.SnapshotOrdinal)
```

Do not call this endpoint the primary hydration mechanism if the app hydrates via WebSocket.

## Implementation plan

## Phase 1: Replace Claw-local WebSocket server with generic sessionstream transport

File:

```text
internal/dashboard/service.go
```

Add import:

```go
wstransport "github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws"
```

Change service field:

```go
// before
ws *protoWSServer

// after
ws *wstransport.Server
```

Replace construction:

```go
// before
ws, err := newProtoWSServer(snapshotProvider{store: s.store})
if err != nil { ... }
s.ws = ws

// after
ws, err := wstransport.NewServer(snapshotProvider{store: s.store})
if err != nil { ... }
s.ws = ws
```

Keep Hub wiring unchanged:

```go
hub, err := sessionstream.NewHub(
    sessionstream.WithSchemaRegistry(reg),
    sessionstream.WithHydrationStore(s.store),
    sessionstream.WithUIFanout(ws),
)
```

Keep handler method:

```go
func (s *Service) WebSocketHandler() http.Handler { return s.ws }
```

Then delete:

```text
internal/dashboard/ws_proto.go
internal/dashboard/ws_proto_test.go
```

Expected fallout:

- tests referring to local adapter internals must be removed or rewritten against `wstransport.Server` behavior;
- imports of `protoWSServer` disappear;
- snapshot ordinal field names may need update from `snap.Ordinal` to `snap.SnapshotOrdinal`.

## Phase 2: Update Claw code for latest sessionstream API names

The updated sessionstream `Snapshot` is:

```go
type Snapshot struct {
    SessionId       SessionId
    SnapshotOrdinal uint64
    Entities        []TimelineEntity
}
```

Search and replace old usages:

```text
snap.Ordinal            -> snap.SnapshotOrdinal
snapshotOrdinal source  -> snap.SnapshotOrdinal
TimelineEntity.Id       remains Id
CreatedOrdinal          now real field
LastEventOrdinal        now real field
```

Files likely affected:

```text
internal/api/dashboard.go
internal/api/dashboard_test.go
internal/api/dashboard_ws_test.go
internal/dashboard/service.go
web/src/ws/snapshotMapping.ts
```

For REST snapshot encoding, change:

```go
CreatedOrdinal:   "0",
LastEventOrdinal: "0",
```

to:

```go
CreatedOrdinal:   fmt.Sprintf("%d", entity.CreatedOrdinal),
LastEventOrdinal: fmt.Sprintf("%d", entity.LastEventOrdinal),
```

For WebSocket snapshots, this should now be handled by generic sessionstream transport.

## Phase 3: Regenerate or align frontend sessionstream transport TypeScript

Current Claw frontend has:

```text
web/src/pb/external/sessionstream/transport_pb.ts
```

The new source of truth is sessionstream’s proto:

```text
/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/sessionstream/proto/sessionstream/v1/transport.proto
```

The generated TS must include:

```ts
ClientFrame
ServerFrame
SnapshotFrame
SnapshotEntity
UiEventFrame
ErrorFrame
```

and `SnapshotEntity` must expose:

```ts
createdOrdinal: bigint
lastEventOrdinal: bigint
```

Do not hand-edit generated files. Either:

- extend Claw’s `buf.gen.yaml` to generate from the sessionstream proto input; or
- add a documented copy/generation script that pulls from the sessionstream module/workspace.

Preferred end state:

```text
buf generate
```

updates both Claw dashboard protobufs and external sessionstream transport protobufs reproducibly.

## Phase 4: Remove legacy HTTP UI and `/v1/runs` routes

File:

```text
internal/api/server.go
```

Remove:

```go
mux.HandleFunc("GET /", s.ui)
mux.HandleFunc("GET /app.js", s.js)
```

Remove legacy route handlers:

```go
startRun
listRuns
getRun
events
messages
rpcEvents
outputDB
limit
after
ui
js
indexHTML
appJS
```

If production static serving is required, replace `/` with a real static React app handler. Do not keep the inline polling UI.

After removing these routes, update tests that hit `/v1/runs`. If those tests are validating runtime behavior, move them to runtime/store tests or CLI tests. If they are validating dashboard behavior, rewrite them against `/api/dashboard/sessions` and WebSocket hydration.

## Phase 5: Remove `--disable-dashboard` and mandatory-dashboard conditionals

File:

```text
internal/commands/root.go
```

Remove field:

```go
DisableDashboard bool `glazed:"disable-dashboard"`
```

Remove flag:

```go
fields.New("disable-dashboard", ...)
```

Simplify server startup:

```go
rt := runtime.New(cfg.RunsDir)
dashOpts := []dashboard.Option{dashboard.WithRuntime(rt)}
...
dash, err := dashboard.NewService(dashOpts...)
if err != nil { return err }
defer dash.Close()

srv := &http.Server{
    Addr: cfg.Addr,
    Handler: api.New(rt, api.WithDashboard(dash), api.WithPresetMaterializer(materializer)).Handler(),
}
```

If `api.New` remains option-based, at minimum make `Handler()` fail early or panic in tests when `dashboard` is nil. Better: change constructor shape to make dashboard required.

## Phase 6: Ensure preset materializer is still wired after cleanup

Current `serveHTTP` builds the dashboard but must also provide preset materializer if preset routes are expected to work. Verify the current server path after cleanup still does:

```go
api.WithPresetMaterializer(materializer)
```

If this is currently missing in the active branch, fix it during cleanup. The preset UI depends on:

```text
/api/dashboard/presets
/api/dashboard/presets/{presetId}/preview
/api/dashboard/presets/{presetId}/start
```

## Phase 7: Tighten frontend to one canonical transport and one canonical API module

Keep generated protobuf transport decoding:

```text
web/src/ws/protobuf.ts
web/src/ws/wsManager.ts
web/src/ws/snapshotMapping.ts
web/src/ws/uiEventMapping.ts
```

Delete unused duplicate API modules after confirming imports:

```text
web/src/api/dashboardApi.ts    # likely old/unused
```

Keep the RTK Query service if it is the canonical path:

```text
web/src/services/dashboardApi.ts
```

Do not introduce web-chat’s internal `{ type: "ui-event" }` canonical frame normalization in Claw. CoinVault’s generated-frame approach is a better match for Claw’s hard protobuf cutover.

## Phase 8: Remove raw-frame ambiguity from user UI

Raw pi RPC frames can remain as domain debug entities, but the UI should not expose them as an unclear primary control.

Rename:

```text
Show raw frames
```

to something like:

```text
Developer: show unmapped RPC frames
```

or move it into a debug/developer pane.

This is not backwards compatibility; it is operator clarity. The important cleanup is to ensure “raw frames” means pi RPC fallback frames, not old WebSocket frames.

## Phase 9: Update tests to assert the new architecture

Remove tests whose only purpose is to preserve old routes or the Claw-local adapter.

Add or update tests to assert:

- `dashboard.Service` uses `wstransport.Server` and has no Claw-local WebSocket adapter;
- WebSocket client sends protobuf JSON oneof subscribe frames;
- WebSocket server sends generated protobuf JSON oneof frames;
- snapshots include nonzero `createdOrdinal` and `lastEventOrdinal` after events;
- no `/v1/runs` routes are mounted;
- no `/app.js` route is mounted;
- no `{ "type": "subscribe" }` WebSocket frames are accepted;
- preset start still works and produces RPC-mode dashboard events.

Suggested validation commands:

```bash
buf lint
buf generate
go test ./internal/dashboard ./internal/api ./internal/presets
cd web && pnpm typecheck
cd web && pnpm test -- src/ws
cd web && pnpm build
```

Then run a fullstack smoke:

```bash
devctl up --force --timeout 900s
```

Validate in browser:

```text
http://127.0.0.1:5173
```

## Expected simplified file ownership after cleanup

### Generic sessionstream owns

```text
sessionstream/proto/sessionstream/v1/transport.proto
sessionstream/pkg/sessionstream/transport/ws/server.go
sessionstream/pkg/sessionstream/hydration/sqlite/store.go
sessionstream/pkg/sessionstream/hub.go
sessionstream/pkg/sessionstream/projection.go
```

### Claw dashboard owns

```text
internal/dashboard/service.go
internal/dashboard/schema.go
internal/dashboard/commands.go
internal/dashboard/frame_mapper.go
internal/dashboard/projector.go
internal/dashboard/observer.go
internal/api/dashboard.go
internal/api/dashboard_presets.go
web/src/ws/wsManager.ts
web/src/ws/protobuf.ts
web/src/ws/snapshotMapping.ts
web/src/ws/uiEventMapping.ts
web/src/services/dashboardApi.ts
```

### Claw should no longer own

```text
internal/dashboard/ws_proto.go
internal/dashboard/ws_proto_test.go
internal/api/server.go inline indexHTML/appJS
internal/api/server.go /v1/runs route handlers
internal/commands/root.go --disable-dashboard flag
unused web/src/api/dashboardApi.ts duplicate module
```

## Migration order with low risk

Do not remove all legacy code in one unvalidated commit. Use ruthless scope, but small commits.

### Commit 1: replace WS adapter

- wire `wstransport.NewServer`;
- delete `ws_proto.go` and its tests;
- update snapshot ordinal names;
- validate backend WS tests.

### Commit 2: update frontend transport artifacts/order metadata

- regenerate sessionstream transport TS if necessary;
- use real snapshot ordinals;
- preserve entity ordering metadata;
- validate WS tests and typecheck.

### Commit 3: remove legacy HTTP UI/routes

- delete inline UI and `/v1/runs` route handlers;
- update API tests;
- ensure preset routes and dashboard routes remain.

### Commit 4: remove legacy startup flag and nil-dashboard mode

- remove `--disable-dashboard`;
- make dashboard mandatory;
- update CLI tests and docs.

### Commit 5: frontend cleanup

- delete duplicate API modules;
- clarify raw-frame UI;
- remove old MSW handlers for deleted endpoints;
- validate Storybook/build.

## Acceptance criteria

The cleanup is complete when all of these are true:

- `internal/dashboard/ws_proto.go` does not exist.
- Claw imports `github.com/go-go-golems/sessionstream/pkg/sessionstream/transport/ws` for dashboard WebSocket transport.
- The dashboard WebSocket endpoint only accepts generated protobuf JSON oneof client frames.
- The dashboard WebSocket endpoint only emits generated protobuf JSON oneof server frames.
- Snapshot entities include real `createdOrdinal` and `lastEventOrdinal` from sessionstream.
- No old `{ "type": "ui-event" }` compatibility exists in Claw transport code.
- No old inline polling UI is served from `internal/api/server.go`.
- No `/v1/runs` runtime polling API is mounted unless a fresh product decision explicitly keeps it.
- `--disable-dashboard` is gone.
- Preset APIs still work.
- Fullstack devctl startup still works.
- A real preset run streams through the generic sessionstream transport and hydrates correctly in the React UI.

## Notes for future maintainers

Do not reintroduce a Claw-specific WebSocket transport to fix an app rendering issue. If the issue is generic transport behavior, fix sessionstream and let web-chat, CoinVault, and Claw all benefit. If the issue is Claw-specific mapping or rendering, fix `internal/dashboard/*` or `web/src/ws/*`.

The boundary should stay clear:

```text
sessionstream: generic typed event/session/hydration/transport substrate
Claw: pi agent runtime domain and dashboard projection/rendering
Pinocchio: chat runtime domain and chat projection/rendering
CoinVault: product-specific chat/widgets/auth domain
```

That boundary is what lets the same transport serve Claw, Pinocchio web-chat, and CoinVault without becoming a bundle of application-specific exceptions.
