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
    - Path: ttmp/2026/05/13/CLAW-DASHBOARD-WS-PROTO--dashboard-websocket-protobuf-transport-implementation-guide/design/01-dashboard-websocket-protobuf-transport-implementation-guide.md
      Note: Implementation guide created in Step 1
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
