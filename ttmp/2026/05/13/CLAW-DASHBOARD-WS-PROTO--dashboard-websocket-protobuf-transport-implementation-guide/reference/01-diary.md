---
Title: Diary
Ticket: CLAW-DASHBOARD-WS-PROTO
Status: active
Topics:
    - dashboard
    - websocket
    - protobuf
    - frontend
    - backend
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../code/gec/2026-03-16--gec-rag/web/src/ws/snapshotMapping.ts
      Note: GEC reference for kind-dispatched snapshot entity unpacking
    - Path: ../../../../../../../../../../code/gec/2026-03-16--gec-rag/web/src/ws/uiEventMapping.ts
      Note: GEC reference for name-dispatched Any payload unpacking
    - Path: internal/dashboard/ws_proto_test.go
      Note: Backend proof that live UI events are emitted as protobuf Any payloads
    - Path: ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/design/01-dashboard-websocket-protobuf-transport-implementation-guide.md
      Note: Implementation guide created in Step 1
    - Path: web/src/ws/mapping.test.ts
      Note: Frontend proof that dashboard Any payloads map into store entities
    - Path: web/src/ws/protobuf.test.ts
      Note: Frontend proof that generated ClientFrame/ServerFrame protobuf JSON encoding works
ExternalSources: []
Summary: Chronological diary for the dashboard WebSocket protobuf transport implementation guide.
LastUpdated: 2026-05-13T18:34:58.184067455-04:00
WhatFor: Use to resume or review the dashboard WebSocket protobuf transport guide work.
WhenToUse: Before implementing the generated sessionstream/dashboard protobuf WebSocket frontend migration.
---



# Diary

## Goal

This diary captures the creation of a docmgr implementation guide for migrating the Claw dashboard WebSocket path to the GEC/CoinVault-style generated protobuf transport and `google.protobuf.Any` payload decoding pattern.

## Step 1: Create the WebSocket protobuf transport guide ticket

I created a dedicated docmgr ticket for the dashboard WebSocket protobuf transport migration so the architecture work is separated from the completed preset protobuf HTTP API migration. The ticket captures the implementation guide, follow-up tasks, and a diary that future frontend/backend implementers can resume from.

The key decision in this step was to treat GEC/CoinVault as the reference pattern: generated TypeScript for the outer `sessionstream.v1.ServerFrame`/`ClientFrame`, generated dashboard payload schemas, and explicit `anyUnpack()` mapping at the frontend boundary.

### Prompt Context

**User prompt (verbatim):** "Ok, do that, write an impementation guide for it, commit at appropriate intervals, keep a diary"

**Assistant interpretation:** Create an implementation guide for applying the GEC/CoinVault protobuf-over-WebSocket pattern to the Claw dashboard, keep it under docmgr, record the work in a diary, and commit the documentation when ready.

**Inferred user intent:** Prepare a concrete, reviewable handoff so the dashboard WebSocket frontend can migrate from hand-written plain JSON assumptions to generated sessionstream and dashboard protobuf contracts.

**Commit (code):** N/A — documentation-only step.

**Commit (docs):** `2f4137fc9700a8a98716743ae9d61ac05153c9ae` — "Docs: guide dashboard websocket protobuf transport"

### What I did

- Created docmgr ticket `CLAW-DASHBOARD-WS-PROTO` with title `Dashboard WebSocket Protobuf Transport Implementation Guide`.
- Added design document:
  - `ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/design/01-dashboard-websocket-protobuf-transport-implementation-guide.md`
- Added diary document:
  - `ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/reference/01-diary.md`
- Added tasks for architecture documentation, backend migration guidance, frontend migration guidance, and diary/file relationship bookkeeping.
- Inspected current Claw dashboard files:
  - `proto/claw/dashboard/v1/dashboard.proto`
  - `buf.gen.yaml`
  - `internal/dashboard/schema.go`
  - `internal/dashboard/service.go`
  - `internal/dashboard/names.go`
  - `internal/api/dashboard.go`
  - `web/src/ws/wsManager.ts`
  - `web/src/types/dashboard.ts`
- Inspected GEC/CoinVault reference files:
  - `/home/manuel/code/gec/2026-03-16--gec-rag/internal/webchat/sessionstream_server.go`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/internal/webchat/coinvault_projection_feature.go`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/proto/coinvault/widgets/v1/widgets.proto`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/web/src/ws/protobuf.ts`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/web/src/ws/uiEventMapping.ts`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/web/src/ws/snapshotMapping.ts`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/web/src/ws/wsManager.ts`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/docs/generated-artifacts.md`

### Why

- The completed preset API migration intentionally left dashboard WebSocket generated TS out because the frontend still assumed plain JSON frames.
- GEC/CoinVault shows the correct next step: generated transport frame decoding plus generated app payload `Any` unpacking.
- A standalone guide reduces the chance that a future implementation mixes HTTP preset protojson, dashboard WebSocket protojson, and store/view model types.

### What worked

- The current backend dashboard service is already closer to the target than expected: it uses `sessionstream`, registers concrete dashboard protobuf messages, and exposes a sessionstream WebSocket handler.
- GEC/CoinVault provided a clear file-by-file template for the frontend migration.
- The guide could be framed mostly as a frontend/codegen migration with backend wire-shape test hardening.

### What didn't work

- N/A. No command failed in this documentation step.

### What I learned

- The current Claw backend WebSocket route already delegates to `sessionstream` and therefore should emit protobuf JSON oneof frames with `google.protobuf.Any` payloads.
- The current Claw frontend `wsManager.ts` still sends legacy `{ type: "subscribe" }` frames and parses legacy `{ type: "ui-event" }` frames, so the main mismatch is in frontend transport decoding and generated TypeScript availability.
- GEC/CoinVault keeps generated external schema mirrors for `sessionstream` and Pinocchio schemas, while app-owned widget schemas are generated by the repo's normal Buf pipeline.

### What was tricky to build

The tricky part was reconciling the recent architectural note that dashboard WebSocket types were intentionally hand-written with the actual backend implementation. The underlying cause is that generated dashboard payload types are only useful if the frontend first decodes the sessionstream transport and `Any` payloads correctly. Without that outer generated transport layer, generated dashboard messages appear incompatible because current frontend code sees plain JSON records without `$typeName` and with stringified 64-bit fields.

The guide resolves this by making the transport migration explicit: first generate/copy `sessionstream.v1` TypeScript, then restore generated `claw.dashboard.v1` TypeScript, then use `fromJson(ServerFrameSchema, ...)` and `anyUnpack()` before mapping into existing Redux/store entities.

### What warrants a second pair of eyes

- Whether `web/src/ws/wsManager.ts` should track hydration per session (`dashboard` plus selected run sessions) instead of using one global `hydrated` boolean.
- Whether the generated `web/src/pb/external/sessionstream/transport_pb.ts` should be produced by a checked-in script or manually copied from a sibling checkout for now.
- Whether any external consumers still send legacy `{ type: "subscribe" }` frames to `/api/dashboard/ws`.

### What should be done in the future

- Implement the guide in focused commits: codegen, frontend protobuf helpers, WebSocket manager migration, tests, and generated artifact docs.
- Add backend WebSocket integration tests that assert `hello`/`snapshot`/`subscribed`/`uiEvent` protobuf JSON oneof frames and `Any` type URLs.
- Decide whether HTTP dashboard snapshots should remain plain lowerCamel JSON or also gain a protobuf-shaped endpoint later.

### Code review instructions

- Start with the design guide:
  - `ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/design/01-dashboard-websocket-protobuf-transport-implementation-guide.md`
- Compare its proposed frontend structure against the GEC reference:
  - `/home/manuel/code/gec/2026-03-16--gec-rag/web/src/ws/protobuf.ts`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/web/src/ws/uiEventMapping.ts`
  - `/home/manuel/code/gec/2026-03-16--gec-rag/web/src/ws/snapshotMapping.ts`
- Validate docmgr hygiene with:
  - `docmgr doctor --ticket CLAW-DASHBOARD-WS-PROTO --stale-after 30`

### Technical details

Commands run during this step:

```bash
docmgr status --summary-only

docmgr ticket create-ticket \
  --ticket CLAW-DASHBOARD-WS-PROTO \
  --title "Dashboard WebSocket Protobuf Transport Implementation Guide" \
  --topics dashboard,websocket,protobuf,frontend,backend

docmgr doc add \
  --ticket CLAW-DASHBOARD-WS-PROTO \
  --doc-type design \
  --title "Dashboard WebSocket Protobuf Transport Implementation Guide"

docmgr doc add \
  --ticket CLAW-DASHBOARD-WS-PROTO \
  --doc-type reference \
  --title "Diary"
```

Reference implementation pattern from GEC/CoinVault:

```ts
export function decodeServerFrame(raw: unknown): ServerFrame {
  return fromJson(ServerFrameSchema, raw as JsonValue, { registry: protobufRegistry });
}

export function encodeSubscribeFrame(sessionId: string, sinceSnapshotOrdinal: number): string {
  const frame = create(ClientFrameSchema, {
    frame: {
      case: "subscribe",
      value: {
        sessionId,
        sinceSnapshotOrdinal: BigInt(sinceSnapshotOrdinal),
      },
    },
  });
  return JSON.stringify(toJson(ClientFrameSchema, frame));
}
```

## Step 2: Hard Cut Dashboard WebSocket to Protobuf Frames

I implemented the guide as a hard cutover: the dashboard WebSocket backend now emits sessionstream protobuf-JSON oneof frames, and the frontend no longer sends or parses legacy `{ type: ... }` WebSocket frames. The frontend decodes generated `sessionstream.v1.ServerFrame` objects, unpacks dashboard `google.protobuf.Any` payloads with generated `claw.dashboard.v1` schemas, and only then maps data into the existing Redux/store entity shape.

The implementation also made the local backend deterministic under the workspace's older sessionstream checkout by adding a dashboard-local protobuf WebSocket fanout adapter. This adapter preserves the existing `sessionstream.Hub`/hydration/projector model while hard-cutting the dashboard wire format to the newer protobuf oneof shape expected by the generated TypeScript client.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Proceed from the guide into implementation, make a breaking hard cutover with no legacy compatibility, commit focused slices, validate, and keep the diary current.

**Inferred user intent:** Finish the dashboard WebSocket protobuf migration rather than leaving it as documentation only, and avoid carrying compatibility shims for old frame shapes.

**Commit (code):** `f41967a` — "Add dashboard websocket protobuf bindings"

**Commit (code):** `fd31046` — "Hard cut dashboard websocket to protobuf frames"

**Commit (code):** `74419f0` — "Use protobuf dashboard websocket frontend"

### What I did

- Extended `buf.gen.yaml` to generate dashboard TypeScript payload bindings in addition to preset bindings.
- Restored/generated:
  - `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts`
- Added external generated sessionstream transport mirror:
  - `web/src/pb/external/sessionstream/transport_pb.ts`
- Added generated artifact policy:
  - `docs/generated-artifacts.md`
- Replaced dashboard backend WebSocket fanout with a dashboard-local protobuf JSON oneof adapter:
  - `internal/dashboard/ws_proto.go`
  - `internal/dashboard/service.go`
- Updated backend WebSocket tests to send/expect protobuf oneof frames:
  - `internal/api/dashboard_ws_test.go`
  - `internal/dashboard/ws_proto_test.go`
- Rewrote frontend WebSocket boundary:
  - `web/src/ws/protobuf.ts`
  - `web/src/ws/snapshotMapping.ts`
  - `web/src/ws/uiEventMapping.ts`
  - `web/src/ws/debugFrames.ts`
  - `web/src/ws/wsManager.ts`
- Removed the legacy plain JSON reducer:
  - `web/src/ws/reduceUIEvent.ts`
- Split wire vs store types by trimming WebSocket frame interfaces from:
  - `web/src/types/dashboard.ts`
  - `web/src/types/index.ts`
- Added frontend mapping/codec tests:
  - `web/src/ws/protobuf.test.ts`
  - `web/src/ws/mapping.test.ts`
- Downgraded `vitest` from `^4.0.18` to `^2.1.9` because the installed Vitest 4.x package tried to import `vite/module-runner`, which Vite 5 does not export.

### Why

- The user requested a hard cutover with no backwards compatibility.
- The current frontend had legacy frame assumptions that were incompatible with protobuf-generated dashboard payload types.
- The workspace's local `sessionstream` checkout still emitted legacy `{type: ...}` frames, so a dashboard-local adapter was the safest way to make the Claw dashboard route obey the protobuf contract without depending on an uncommitted sibling repository change.
- Generated sessionstream transport types let the frontend use the same outer frame model as GEC/CoinVault.

### What worked

- `buf generate` produced dashboard TypeScript payload schemas successfully after extending the type filter.
- The copied sessionstream transport TS mirror worked with `@bufbuild/protobuf` and decoded protobuf JSON oneof frames correctly.
- Backend tests now verify `hello`, `snapshot`, `subscribed`, `pong`, and live `uiEvent` frames in protobuf JSON oneof shape.
- Frontend tests verify subscribe/ping/unsubscribe encoding, `ServerFrame` decoding, and `Any` payload unpacking for both UI events and snapshots.
- Final validation passed:
  - `buf lint`
  - `buf generate`
  - `go test ./...`
  - `cd web && pnpm typecheck`
  - `cd web && pnpm test -- src/ws`
  - `cd web && pnpm build`

### What didn't work

- Initial frontend test run failed before executing tests:

```text
Error [ERR_PACKAGE_PATH_NOT_EXPORTED]: Package subpath './module-runner' is not defined by "exports" in .../node_modules/vite/package.json imported from .../node_modules/vitest/dist/chunks/cli-api.B5majYba.js
```

- The failing command was:

```bash
cd web && pnpm test -- --run src/ws
```

- Root cause: `vitest` resolved to `4.1.6` while the project uses Vite 5.4.x. Vitest 4.x expects `vite/module-runner`, which is not exported by Vite 5.
- Fix:

```bash
cd web && pnpm add -D vitest@2.1.9
```

- A temporary `GOWORK=off go test ./internal/api ...` check also exposed that this repo currently relies on the workspace `sessionstream` checkout because module-cache `sessionstream@v0.0.3` has renamed `Snapshot.Ordinal` to `Snapshot.SnapshotOrdinal`. The committed implementation targets the active workspace build and avoids changing sibling repositories.

### What I learned

- The backend route name was not enough: even though `/api/dashboard/ws` already delegated to a sessionstream handler, the active workspace handler still used the legacy JSON envelope shape.
- A hard cutover can be implemented locally by replacing only the dashboard WebSocket fanout adapter while preserving `sessionstream.Hub`, projections, hydration store, and command handling.
- The frontend generated protobuf boundary is clean once three layers are kept separate:
  - generated sessionstream transport frame types,
  - generated `claw.dashboard.v1` payload types,
  - hand-written store/view `TimelineEntity` types.

### What was tricky to build

The hardest part was the mismatch between the documented/module-cache `sessionstream@v0.0.3` transport and the local workspace `sessionstream` checkout used by this repo's `go.work`. The symptom was that backend tests still received legacy frames like `{"type":"hello","connectionId":"conn-1"}` even after the frontend was migrated to generated `ServerFrame` decoding.

I resolved this without a compatibility shim by making the dashboard service use a new `protoWSServer` in `internal/dashboard/ws_proto.go`. It implements `http.Handler` and `sessionstream.UIFanout`, accepts only protobuf JSON oneof client frames, emits only protobuf JSON oneof server frames, and packs timeline/UI payloads as `google.protobuf.Any` using `anypb.New` plus `protojson`.

### What warrants a second pair of eyes

- The dashboard-local protobuf WebSocket adapter intentionally duplicates part of sessionstream's newer transport behavior. Review whether to keep it long-term or remove it once the workspace `sessionstream` checkout is updated.
- The adapter currently emits placeholder snapshot entity ordinals (`"0"`) because the active local `sessionstream.TimelineEntity` does not expose created/last-event ordinals.
- `wsManager.ts` now tracks hydration per session. Review multi-session edge cases when rapidly switching selected runs.
- The external sessionstream TS mirror is copied, not regenerated by a first-class script in this repo.

### What should be done in the future

- Add a script for refreshing `web/src/pb/external/sessionstream/transport_pb.ts` from the owning sessionstream repository.
- Align the local workspace `sessionstream` checkout with the newer protobuf transport implementation, then consider deleting the dashboard-local adapter if it becomes redundant.
- Consider adding Playwright/fullstack smoke coverage for actual browser WebSocket hydration.

### Code review instructions

- Start with the backend adapter:
  - `internal/dashboard/ws_proto.go`
  - `internal/dashboard/service.go`
  - `internal/dashboard/ws_proto_test.go`
  - `internal/api/dashboard_ws_test.go`
- Then review the generated/frontend boundary:
  - `web/src/ws/protobuf.ts`
  - `web/src/ws/snapshotMapping.ts`
  - `web/src/ws/uiEventMapping.ts`
  - `web/src/ws/wsManager.ts`
- Finally review generated artifacts and dependency changes:
  - `buf.gen.yaml`
  - `docs/generated-artifacts.md`
  - `web/package.json`
  - `web/pnpm-lock.yaml`

Validation commands:

```bash
buf lint
buf generate
go test ./...
cd web && pnpm typecheck
cd web && pnpm test -- src/ws
cd web && pnpm build
```

### Technical details

Hard-cut client subscribe frame:

```json
{
  "subscribe": {
    "sessionId": "dashboard",
    "sinceSnapshotOrdinal": "0"
  }
}
```

Hard-cut server UI event frame:

```json
{
  "uiEvent": {
    "sessionId": "dashboard",
    "eventOrdinal": "7",
    "name": "ClawRunUpsert",
    "payload": {
      "@type": "type.googleapis.com/claw.dashboard.v1.ClawRunUpsert",
      "run": {
        "runId": "run-1",
        "status": "running"
      }
    }
  }
}
```

Frontend decoding boundary:

```ts
const frame = decodeServerFrame(JSON.parse(raw));
if (frame.frame.case === 'uiEvent') {
  const entities = parseUIEventEntities(frame.frame.value);
  // dispatch entities into Redux
}
```
