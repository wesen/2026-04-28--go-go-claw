---
Title: Dashboard WebSocket Protobuf Transport Implementation Guide
Ticket: CLAW-DASHBOARD-WS-PROTO
Status: active
Topics:
    - dashboard
    - websocket
    - protobuf
    - frontend
    - backend
DocType: design
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../code/gec/2026-03-16--gec-rag/web/src/ws/protobuf.ts
      Note: GEC reference implementation for generated sessionstream frame decoding and Any payload registry
    - Path: docs/generated-artifacts.md
      Note: Generated artifact policy for dashboard and sessionstream protobuf bindings
    - Path: internal/dashboard/schema.go
      Note: Backend schema registration already maps dashboard events
    - Path: internal/dashboard/service.go
      Note: Dashboard service wires schema registry
    - Path: internal/dashboard/ws_proto.go
      Note: Implemented hard-cut protobuf JSON WebSocket fanout adapter for dashboard
    - Path: proto/claw/dashboard/v1/dashboard.proto
      Note: Source of truth for dashboard WebSocket payload schemas
    - Path: web/src/types/dashboard.ts
      Note: Current hand-written dashboard wire/store types to split into generated wire types and store-level view types
    - Path: web/src/ws/protobuf.ts
      Note: Generated sessionstream ClientFrame/ServerFrame frontend codec
    - Path: web/src/ws/snapshotMapping.ts
      Note: Generated Any snapshot payload mapper
    - Path: web/src/ws/uiEventMapping.ts
      Note: Generated Any UI event payload mapper
    - Path: web/src/ws/wsManager.ts
      Note: Current frontend WebSocket manager to migrate from legacy frame.type parsing to generated ServerFrame handling
ExternalSources: []
Summary: Implementation guide for migrating the Claw dashboard WebSocket frontend to generated sessionstream and dashboard protobuf types, following the GEC/CoinVault pattern.
LastUpdated: 2026-05-13T18:34:58.072995797-04:00
WhatFor: Use when implementing a protobuf-backed dashboard WebSocket transport and frontend decoder.
WhenToUse: Before replacing the current hand-written dashboard WebSocket TypeScript types with generated sessionstream and claw.dashboard.v1 schemas.
---



# Dashboard WebSocket Protobuf Transport Implementation Guide

## Goal

Migrate the dashboard WebSocket client from hand-written JSON frame and payload types to the GEC/CoinVault pattern:

```text
WebSocket JSON text
  -> generated sessionstream.v1.ServerFrame TypeScript type
    -> google.protobuf.Any payload
      -> generated claw.dashboard.v1 protobuf payload
        -> app/store TimelineEntity and run-list state
```

The backend dashboard service is already built on `sessionstream` and already registers concrete dashboard protobuf payloads. The main implementation work is to generate and consume the matching TypeScript contracts, replace the current legacy/plain-frame frontend parser, and add tests that lock the exact protobuf JSON wire shape.

## Why this exists

The preset HTTP API is already protobuf-backed through `protojson`/`fromJson`, but the dashboard WebSocket frontend currently uses hand-written plain JSON TypeScript contracts in `web/src/types/dashboard.ts` and sends legacy frames such as:

```json
{ "type": "subscribe", "sessionId": "dashboard", "sinceOrdinal": "0" }
```

The `sessionstream` WebSocket transport expects protobuf JSON oneof frames such as:

```json
{
  "subscribe": {
    "sessionId": "dashboard",
    "sinceSnapshotOrdinal": "0"
  }
}
```

and emits server frames such as:

```json
{
  "uiEvent": {
    "sessionId": "dashboard",
    "eventOrdinal": "12",
    "name": "ClawRunUpsert",
    "payload": {
      "@type": "type.googleapis.com/claw.dashboard.v1.ClawRunUpsert",
      "run": {
        "runId": "run-123",
        "status": "running"
      }
    }
  }
}
```

GEC/CoinVault demonstrates the more robust frontend strategy: generate TypeScript for `sessionstream.v1.transport.proto`, generate/copy app payload schemas, decode the full `ServerFrame` with `fromJson(ServerFrameSchema, ...)`, and unpack `Any` payloads with `anyUnpack(payload, SpecificPayloadSchema)`.

## Current Claw dashboard state

### Backend is already protobuf/sessionstream-oriented

Relevant files:

- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/service.go`
- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/schema.go`
- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/dashboard/names.go`
- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/proto/claw/dashboard/v1/dashboard.proto`
- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/internal/api/dashboard.go`

`internal/dashboard/service.go` creates:

```go
reg, err := NewSchemaRegistry()
ws, err := wstransport.NewServer(snapshotProvider{store: s.store})
hub, err := sessionstream.NewHub(
    sessionstream.WithSchemaRegistry(reg),
    sessionstream.WithHydrationStore(s.store),
    sessionstream.WithUIFanout(ws),
)
```

`internal/dashboard/schema.go` registers concrete protobuf payloads:

```go
reg.RegisterUIEvent(UIClawRunUpsert, &dashboardv1.ClawRunUpsert{})
reg.RegisterUIEvent(UIClawMessageUpsert, &dashboardv1.ClawMessageUpsert{})
reg.RegisterTimelineEntity(EntityClawRun, &dashboardv1.ClawRunEntity{})
reg.RegisterTimelineEntity(EntityClawMessage, &dashboardv1.ClawMessageEntity{})
```

The WebSocket route already delegates to the sessionstream transport:

```go
func (s *Server) dashboardWS(w http.ResponseWriter, r *http.Request) {
    s.dashboard.WebSocketHandler().ServeHTTP(w, r)
}
```

### Frontend currently treats dashboard WebSocket frames as hand-written JSON

Relevant files:

- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/ws/wsManager.ts`
- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/ws/reduceUIEvent.ts`
- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/types/dashboard.ts`
- `/home/manuel/workspaces/2026-05-12/pi-agent-dashboard/2026-04-28--go-go-claw/web/src/store/dashboardSlice.ts`

The current client parses raw JSON into a hand-written `ServerFrame`, switches on `frame.type`, and sends `{type: "subscribe"}` frames. This should be replaced by generated `ClientFrameSchema`/`ServerFrameSchema` decoding.

### Current TS protobuf generation intentionally excludes dashboard types

`buf.gen.yaml` currently limits TypeScript generation to `claw.presets.v1.*`. That was correct for the earlier HTTP preset migration because the dashboard WebSocket frontend could not consume generated dashboard types against the old plain JSON assumptions.

This guide describes the follow-up that makes generated dashboard TS useful by decoding the actual sessionstream protobuf JSON transport.

## Reference implementation: GEC/CoinVault

GEC/CoinVault repo:

- `/home/manuel/code/gec/2026-03-16--gec-rag`

Key files:

- `internal/webchat/sessionstream_server.go`: builds a canonical sessionstream WebSocket server.
- `internal/webchat/coinvault_projection_feature.go`: registers app-specific widget events/UI events/entities with concrete protobuf messages.
- `proto/coinvault/widgets/v1/widgets.proto`: app-specific widget payload schema.
- `web/src/pb/external/sessionstream/transport_pb.ts`: generated external sessionstream transport mirror.
- `web/src/pb/external/pinocchio/chat_pb.ts`: generated external Pinocchio chat payload mirror.
- `web/src/pb/proto/coinvault/widgets/v1/widgets_pb.ts`: generated app payload schemas.
- `web/src/ws/protobuf.ts`: `createRegistry`, `decodeServerFrame`, `encodeSubscribeFrame`, and debug payload unpacking.
- `web/src/ws/uiEventMapping.ts`: switch on `UiEventFrame.name`, then `anyUnpack` to specific schema.
- `web/src/ws/snapshotMapping.ts`: switch on `SnapshotEntity.kind`, then `anyUnpack` to specific entity schema.
- `web/src/ws/wsManager.ts`: uses generated `ServerFrame` oneof cases instead of legacy `type` fields.
- `docs/generated-artifacts.md`: explains generated artifact policy and external schema mirrors.

The Claw migration should copy the *shape* of those files, not their CoinVault domain data.

## Target architecture

### Backend wire contract

Keep the existing route:

```text
GET /api/dashboard/ws
```

The route serves `sessionstream.v1.ServerFrame` as protobuf JSON text. Payloads are `google.protobuf.Any` values containing `claw.dashboard.v1.*` messages.

Client frames:

```proto
message ClientFrame {
  oneof frame {
    SubscribeRequest subscribe = 1;
    UnsubscribeRequest unsubscribe = 2;
    PingFrame ping = 3;
    PongFrame pong = 4;
  }
}
```

Server frames:

```proto
message ServerFrame {
  oneof frame {
    HelloFrame hello = 1;
    SnapshotFrame snapshot = 2;
    SubscribedFrame subscribed = 3;
    UnsubscribedFrame unsubscribed = 4;
    UiEventFrame ui_event = 5;
    ErrorFrame error = 6;
    PingFrame ping = 7;
    PongFrame pong = 8;
  }
}
```

Dashboard payload mapping:

| Sessionstream location | Discriminator | Protobuf payload schema |
|---|---:|---|
| `UiEventFrame.name` | `ClawRunUpsert` | `claw.dashboard.v1.ClawRunUpsert` |
| `UiEventFrame.name` | `ClawMessageUpsert` | `claw.dashboard.v1.ClawMessageUpsert` |
| `UiEventFrame.name` | `ClawToolExecutionUpsert` | `claw.dashboard.v1.ClawToolExecutionUpsert` |
| `UiEventFrame.name` | `ClawBashExecutionUpsert` | `claw.dashboard.v1.ClawBashExecutionUpsert` |
| `UiEventFrame.name` | `ClawThinkingUpsert` | `claw.dashboard.v1.ClawThinkingUpsert` |
| `UiEventFrame.name` | `ClawRawFrameUpsert` | `claw.dashboard.v1.ClawRawFrameUpsert` |
| `UiEventFrame.name` | `ClawRunListChanged` | `claw.dashboard.v1.ClawRunListChanged` |
| `SnapshotEntity.kind` | `ClawRun` | `claw.dashboard.v1.ClawRunEntity` |
| `SnapshotEntity.kind` | `ClawMessage` | `claw.dashboard.v1.ClawMessageEntity` |
| `SnapshotEntity.kind` | `ClawToolExecution` | `claw.dashboard.v1.ClawToolExecutionEntity` |
| `SnapshotEntity.kind` | `ClawBashExecution` | `claw.dashboard.v1.ClawBashExecutionEntity` |
| `SnapshotEntity.kind` | `ClawThinking` | `claw.dashboard.v1.ClawThinkingEntity` |
| `SnapshotEntity.kind` | `ClawRawFrame` | `claw.dashboard.v1.ClawRawFrameEntity` |

### Frontend modules to introduce

Create GEC-style modules:

```text
web/src/ws/protobuf.ts
web/src/ws/snapshotMapping.ts
web/src/ws/uiEventMapping.ts
web/src/ws/debugFrames.ts
```

The existing `web/src/ws/wsManager.ts` should become a small orchestration layer:

```text
raw WebSocket message
  -> JSON.parse
  -> decodeServerFrame(parsed)
  -> switch frame.frame.case
      hello      -> send generated subscribe frame(s)
      snapshot   -> parseSnapshotEntity for each entity
      subscribed -> mark subscribed/connected
      uiEvent    -> parseUIEventEntities and dispatch
      error      -> dispatch error/debug event
```

## Implementation phases

### Phase 1: Generate TypeScript contracts for sessionstream transport and dashboard payloads

#### 1.1 Add/generated sessionstream external mirror

Add generated sessionstream transport TS to:

```text
web/src/pb/external/sessionstream/transport_pb.ts
```

Canonical source:

```text
/home/manuel/go/pkg/mod/github.com/go-go-golems/sessionstream@v0.0.3/proto/sessionstream/v1/transport.proto
```

Preferred long-term source if a sibling checkout exists:

```text
../sessionstream/proto/sessionstream/v1/transport.proto
```

Suggested generation approach:

```yaml
# buf.sessionstream-web.gen.yaml (helper/template, not necessarily part of main buf.gen.yaml)
version: v2
plugins:
  - remote: buf.build/bufbuild/es
    out: web/src/pb/external/sessionstream
    opt:
      - target=ts
      - import_extension=none
```

Because Buf output paths are relative to the module that owns the schema, it may be simpler to generate from the sessionstream repo/module into a temporary directory and copy the resulting `transport_pb.ts` into this repo. Document the upstream version/commit in `docs/generated-artifacts.md` if that document is added.

#### 1.2 Add dashboard TS generation

Update `buf.gen.yaml` so TypeScript generation also includes dashboard payload types.

Current preset-only filter should be extended with dashboard types, for example:

```yaml
    types:
      # existing claw.presets.v1.* entries stay
      - claw.dashboard.v1.StartRunCommand
      - claw.dashboard.v1.StopRunCommand
      - claw.dashboard.v1.AbortRunCommand
      - claw.dashboard.v1.GetRunStateCommand
      - claw.dashboard.v1.ClawRunCreated
      - claw.dashboard.v1.ClawRunStatusChanged
      - claw.dashboard.v1.ClawAgentStarted
      - claw.dashboard.v1.ClawAgentEnded
      - claw.dashboard.v1.ClawAgentTextDelta
      - claw.dashboard.v1.ClawAgentTextFinished
      - claw.dashboard.v1.ClawAgentThinkingDelta
      - claw.dashboard.v1.ClawAgentThinkingFinished
      - claw.dashboard.v1.ClawToolExecutionStarted
      - claw.dashboard.v1.ClawToolExecutionUpdate
      - claw.dashboard.v1.ClawToolExecutionFinished
      - claw.dashboard.v1.ClawTurnStarted
      - claw.dashboard.v1.ClawTurnFinished
      - claw.dashboard.v1.ClawBashExecution
      - claw.dashboard.v1.ClawProcessOutput
      - claw.dashboard.v1.ClawRawFrameEvent
      - claw.dashboard.v1.ClawRunEntity
      - claw.dashboard.v1.ClawMessageEntity
      - claw.dashboard.v1.ClawToolExecutionEntity
      - claw.dashboard.v1.ClawBashExecutionEntity
      - claw.dashboard.v1.ClawThinkingEntity
      - claw.dashboard.v1.ClawRawFrameEntity
      - claw.dashboard.v1.ClawRunUpsert
      - claw.dashboard.v1.ClawMessageUpsert
      - claw.dashboard.v1.ClawToolExecutionUpsert
      - claw.dashboard.v1.ClawBashExecutionUpsert
      - claw.dashboard.v1.ClawThinkingUpsert
      - claw.dashboard.v1.ClawRawFrameUpsert
      - claw.dashboard.v1.ClawRunListChanged
```

Expected new generated file:

```text
web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts
```

This file was previously removed because the frontend did not decode protobuf-shaped WS payloads. It is now intentionally restored as part of a real protobuf-over-WS frontend migration.

#### 1.3 Validate generation

Run:

```bash
buf lint
buf generate
cd web && pnpm typecheck
```

If generated dashboard TS exposes `int64` fields as `bigint`, keep them as `bigint` at the protobuf boundary and convert explicitly in mapping helpers.

### Phase 2: Add frontend protobuf utilities

Create `web/src/ws/protobuf.ts` modeled on GEC:

```ts
import { create, createRegistry, fromJson, toJson, type JsonValue } from '@bufbuild/protobuf';
import { anyUnpack } from '@bufbuild/protobuf/wkt';
import {
  ClientFrameSchema,
  ServerFrameSchema,
  type ServerFrame,
  type UiEventFrame,
} from '@/pb/external/sessionstream/transport_pb';
import {
  ClawRunUpsertSchema,
  ClawMessageUpsertSchema,
  ClawToolExecutionUpsertSchema,
  ClawBashExecutionUpsertSchema,
  ClawThinkingUpsertSchema,
  ClawRawFrameUpsertSchema,
  ClawRunListChangedSchema,
  ClawRunEntitySchema,
  ClawMessageEntitySchema,
  ClawToolExecutionEntitySchema,
  ClawBashExecutionEntitySchema,
  ClawThinkingEntitySchema,
  ClawRawFrameEntitySchema,
} from '@/pb/proto/claw/dashboard/v1/dashboard_pb';

export const protobufRegistry = createRegistry(
  ClawRunUpsertSchema,
  ClawMessageUpsertSchema,
  ClawToolExecutionUpsertSchema,
  ClawBashExecutionUpsertSchema,
  ClawThinkingUpsertSchema,
  ClawRawFrameUpsertSchema,
  ClawRunListChangedSchema,
  ClawRunEntitySchema,
  ClawMessageEntitySchema,
  ClawToolExecutionEntitySchema,
  ClawBashExecutionEntitySchema,
  ClawThinkingEntitySchema,
  ClawRawFrameEntitySchema,
);

export function numberFromBigInt(value: bigint | number | string | undefined): number {
  if (typeof value === 'bigint') return Number(value);
  if (typeof value === 'number') return Number.isFinite(value) ? value : 0;
  if (typeof value === 'string' && value.trim()) {
    const n = Number(value);
    return Number.isFinite(n) ? n : 0;
  }
  return 0;
}

export function decodeServerFrame(raw: unknown): ServerFrame {
  return fromJson(ServerFrameSchema, raw as JsonValue, { registry: protobufRegistry });
}

export function encodeSubscribeFrame(sessionId: string, sinceSnapshotOrdinal = 0): string {
  const frame = create(ClientFrameSchema, {
    frame: {
      case: 'subscribe',
      value: {
        sessionId,
        sinceSnapshotOrdinal: BigInt(sinceSnapshotOrdinal),
      },
    },
  });
  return JSON.stringify(toJson(ClientFrameSchema, frame));
}

export function encodeUnsubscribeFrame(sessionId: string): string {
  const frame = create(ClientFrameSchema, {
    frame: { case: 'unsubscribe', value: { sessionId } },
  });
  return JSON.stringify(toJson(ClientFrameSchema, frame));
}

export function encodePingFrame(nonce = ''): string {
  const frame = create(ClientFrameSchema, {
    frame: { case: 'ping', value: { nonce } },
  });
  return JSON.stringify(toJson(ClientFrameSchema, frame));
}
```

### Phase 3: Add snapshot entity mapping

Create `web/src/ws/snapshotMapping.ts`.

Responsibilities:

1. Switch on `SnapshotEntity.kind`.
2. Unpack `entity.payload` with the exact dashboard entity schema.
3. Convert protobuf `bigint` fields into UI-safe `number` fields if the Redux state keeps numbers.
4. Return the existing store-level `TimelineEntity` shape.

Example sketch:

```ts
import { anyUnpack } from '@bufbuild/protobuf/wkt';
import type { SnapshotEntity as ProtoSnapshotEntity } from '@/pb/external/sessionstream/transport_pb';
import {
  ClawRunEntitySchema,
  ClawMessageEntitySchema,
  ClawToolExecutionEntitySchema,
  ClawBashExecutionEntitySchema,
  ClawThinkingEntitySchema,
  ClawRawFrameEntitySchema,
} from '@/pb/proto/claw/dashboard/v1/dashboard_pb';
import type { TimelineEntity } from '@/types/dashboard';
import { numberFromBigInt } from './protobuf';

export function parseSnapshotEntity(entity: ProtoSnapshotEntity): TimelineEntity | null {
  switch (entity.kind) {
    case 'ClawRun': {
      const payload = entity.payload ? anyUnpack(entity.payload, ClawRunEntitySchema) : undefined;
      if (!payload) return null;
      return {
        kind: 'ClawRun',
        id: payload.runId || entity.id,
        tombstone: entity.tombstone,
        payload: {
          runId: payload.runId,
          inputDbPath: payload.inputDbPath,
          outputDbPath: payload.outputDbPath,
          agentImage: payload.agentImage,
          status: payload.status,
          error: payload.error,
          startedAtMs: numberFromBigInt(payload.startedAtMs),
          finishedAtMs: numberFromBigInt(payload.finishedAtMs),
          durationMs: numberFromBigInt(payload.durationMs),
          prompt: payload.prompt,
        },
      };
    }
    // Repeat for ClawMessage, ClawToolExecution, ClawBashExecution, ClawThinking, ClawRawFrame.
    default:
      return null;
  }
}
```

Do not silently map unknown `kind` values into fake UI entities unless the dashboard explicitly needs a raw debug row. Unknown kinds should be visible in debug logging and ignored by the core reducer.

### Phase 4: Add UI event mapping

Create `web/src/ws/uiEventMapping.ts`.

Responsibilities:

1. Switch on `UiEventFrame.name`.
2. Unpack with the exact `*UpsertSchema`.
3. Convert the upsert payload into one or more existing store `TimelineEntity` upserts.
4. Preserve `ClawRunListChanged` behavior for the aggregate dashboard session.

Example sketch:

```ts
import { anyUnpack } from '@bufbuild/protobuf/wkt';
import type { UiEventFrame } from '@/pb/external/sessionstream/transport_pb';
import {
  ClawRunUpsertSchema,
  ClawMessageUpsertSchema,
  ClawRunListChangedSchema,
} from '@/pb/proto/claw/dashboard/v1/dashboard_pb';
import type { TimelineEntity } from '@/types/dashboard';
import { numberFromBigInt } from './protobuf';

export type ParsedDashboardUIEvent = {
  entities: TimelineEntity[];
  runList?: TimelineEntity[];
};

export function parseUIEvent(frame: UiEventFrame): ParsedDashboardUIEvent | null {
  switch (frame.name) {
    case 'ClawRunUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRunUpsertSchema) : undefined;
      if (!payload?.run) return null;
      const run = payload.run;
      return {
        entities: [{
          kind: 'ClawRun',
          id: run.runId,
          tombstone: false,
          payload: {
            runId: run.runId,
            status: run.status,
            error: run.error,
            startedAtMs: numberFromBigInt(run.startedAtMs),
            finishedAtMs: numberFromBigInt(run.finishedAtMs),
            durationMs: numberFromBigInt(run.durationMs),
            inputDbPath: run.inputDbPath,
            outputDbPath: run.outputDbPath,
            agentImage: run.agentImage,
            prompt: run.prompt,
          },
        }],
      };
    }
    case 'ClawMessageUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawMessageUpsertSchema) : undefined;
      if (!payload?.message) return null;
      // map payload.message to existing ClawMessage entity shape
      return { entities: [/* ... */] };
    }
    case 'ClawRunListChanged': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRunListChangedSchema) : undefined;
      if (!payload) return null;
      return {
        entities: payload.runs.map((run) => ({
          kind: 'ClawRun',
          id: run.runId,
          tombstone: false,
          payload: { /* normalized run */ },
        })),
      };
    }
    default:
      return null;
  }
}
```

If `reduceUIEvent.ts` already contains correct domain projection logic, either:

- refactor its helpers so `uiEventMapping.ts` calls them after unpacking typed payloads, or
- replace `reduceUIEvent.ts` with the generated-schema-driven mapper.

Avoid maintaining two divergent projectors.

### Phase 5: Rewrite `wsManager.ts` around generated frames

Replace the current `frame.type` logic with `frame.frame.case` logic.

Current behavior to preserve:

- Subscribe to aggregate `dashboard` session on connect.
- Allow selecting a per-run session via `selectRun(runId, dispatch)`.
- Buffer live UI events until the first snapshot hydrates.
- Dispatch debug events.
- Track last ordinal.
- Keep ping/pong lifecycle.

Target sketch:

```ts
ws.onmessage = (event) => {
  if (currentNonce !== this.nonce) return;
  try {
    const parsed = JSON.parse(String(event.data));
    const frame = decodeServerFrame(parsed);
    this.handleFrame(frame, dispatch);
  } catch (err) {
    dispatch(dashboardSlice.actions.pushDebugEvent({
      name: 'ws-decode-error',
      ordinal: 0,
      payload: String(err).slice(0, 200),
    }));
  }
};
```

Switch example:

```ts
private handleFrame(frame: ServerFrame, dispatch: AppDispatch): void {
  switch (frame.frame.case) {
    case 'hello':
      dispatch(dashboardSlice.actions.setConnectionId(frame.frame.value.connectionId));
      this.subscribe(DASHBOARD_SESSION_ID, 0);
      return;

    case 'snapshot': {
      const snapshot = frame.frame.value;
      const entities = snapshot.entities
        .map(parseSnapshotEntity)
        .filter((entity): entity is TimelineEntity => entity !== null);
      dispatch(dashboardSlice.actions.applySnapshot({
        entities,
        ordinal: numberFromBigInt(snapshot.snapshotOrdinal),
      }));
      this.hydrated = true;
      this.flushBuffered(dispatch);
      dispatch(dashboardSlice.actions.setWsStatus('hydrated'));
      return;
    }

    case 'subscribed':
      return;

    case 'uiEvent':
      if (!this.hydrated) {
        this.pendingFrames.push(frame.frame.value);
        return;
      }
      this.applyUIEvent(frame.frame.value, dispatch);
      return;

    case 'error':
      dispatch(dashboardSlice.actions.pushDebugEvent({
        name: 'ws-error',
        ordinal: 0,
        payload: frame.frame.value.message,
      }));
      return;

    case 'pong':
      return;

    default:
      return;
  }
}
```

Subscribe/unsubscribe/ping must use generated encoders:

```ts
private sendSubscribe(sessionId: string, since = 0): void {
  if (this.ws?.readyState === WebSocket.OPEN) {
    this.ws.send(encodeSubscribeFrame(sessionId, since));
  }
}
```

### Phase 6: Reconcile `web/src/types/dashboard.ts`

Do not delete all hand-written app-level types blindly. Split them into two categories:

1. **Delete/replace transport types**: `HelloFrame`, `SnapshotFrame`, `SubscribedFrame`, `UIEventFrame`, `ClientSubscribeFrame`, `ServerFrame` should come from generated `sessionstream` TS.
2. **Keep app/store projection types**: `TimelineEntity`, display DTOs, and UI convenience shapes can remain hand-written if they represent Redux/view state rather than wire payloads.

Recommended naming:

```text
wire schema: generated protobuf TypeScript
store schema: hand-written UI state TypeScript
```

This avoids leaking protobuf `bigint` and optional-field semantics into every component.

### Phase 7: Add tests with protobuf JSON fixtures

Add frontend tests mirroring GEC:

```text
web/src/ws/protobuf.test.ts
web/src/ws/snapshotMapping.test.ts
web/src/ws/uiEventMapping.test.ts
web/src/ws/wsManager.test.ts
```

Fixture examples should use real sessionstream/protojson shape.

#### Subscribe encoder test

```ts
expect(JSON.parse(encodeSubscribeFrame('dashboard', 42))).toEqual({
  subscribe: {
    sessionId: 'dashboard',
    sinceSnapshotOrdinal: '42',
  },
});
```

#### UI event decode test

```ts
const frame = decodeServerFrame({
  uiEvent: {
    sessionId: 'dashboard',
    eventOrdinal: '3',
    name: 'ClawRunUpsert',
    payload: {
      '@type': 'type.googleapis.com/claw.dashboard.v1.ClawRunUpsert',
      run: {
        runId: 'run-1',
        status: 'running',
        startedAtMs: '1710000000000',
      },
    },
  },
});

expect(frame.frame.case).toBe('uiEvent');
const parsed = parseUIEvent(frame.frame.value);
expect(parsed?.entities[0]).toMatchObject({
  kind: 'ClawRun',
  id: 'run-1',
  payload: { status: 'running' },
});
```

#### Snapshot decode test

```ts
const frame = decodeServerFrame({
  snapshot: {
    sessionId: 'run-1',
    snapshotOrdinal: '9',
    entities: [{
      kind: 'ClawMessage',
      id: 'msg-1',
      createdOrdinal: '7',
      lastEventOrdinal: '8',
      payload: {
        '@type': 'type.googleapis.com/claw.dashboard.v1.ClawMessageEntity',
        messageId: 'msg-1',
        runId: 'run-1',
        role: 'assistant',
        text: 'hello',
      },
    }],
  },
});
```

### Phase 8: Add backend integration tests that assert protobuf JSON wire shape

Existing backend WebSocket tests should be extended to assert the real oneof frame names and `Any` payload type URLs.

Test requirements:

1. Client sends generated/protojson-compatible subscribe shape:

```json
{"subscribe":{"sessionId":"dashboard","sinceSnapshotOrdinal":"0"}}
```

2. Server responds with frames using oneof keys:

```json
{"hello":{...}}
{"snapshot":{...}}
{"subscribed":{...}}
```

3. A live dashboard event produces:

```json
{
  "uiEvent": {
    "name": "ClawRunUpsert",
    "payload": {
      "@type": "type.googleapis.com/claw.dashboard.v1.ClawRunUpsert"
    }
  }
}
```

Do not assert legacy `{ "type": "ui-event" }` frames after this migration.

### Phase 9: Update generated artifact documentation

Add or update a generated-artifacts section that states:

- `proto/claw/dashboard/v1/dashboard.proto` is the source of truth for dashboard WS payloads.
- `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts` is generated and committed.
- `web/src/pb/external/sessionstream/transport_pb.ts` is generated from sessionstream and committed as an external mirror.
- Do not hand-edit generated files.
- If sessionstream changes, regenerate/copy the external mirror and record upstream version/commit.

Recommended file:

```text
docs/generated-artifacts.md
```

or a section in this ticket if the repo does not need a permanent docs file yet.

### Phase 10: Validation

Run:

```bash
buf lint
buf generate
go test ./internal/dashboard ./internal/api ./...
cd web && pnpm typecheck
cd web && pnpm test -- --run web/src/ws
cd web && pnpm build
```

If Storybook fixtures include WS payloads, also run:

```bash
cd web && pnpm build-storybook
```

## Migration risks and review notes

### BigInt handling

`sessionstream` ordinals and dashboard `int64` timestamp/duration fields become `bigint` in generated TypeScript. Convert them at the mapping boundary, not inside components.

Fields to check:

- `snapshotOrdinal`
- `eventOrdinal`
- `createdOrdinal`
- `lastEventOrdinal`
- `startedAtMs`
- `finishedAtMs`
- `durationMs`
- `createdAtMs`
- `updatedAtMs`
- `executedAtMs`
- `observedAtMs`

### Store vs wire schema

Generated protobuf types are wire/domain contracts. Redux/component state can remain plain JavaScript objects. Keep a clear boundary:

```text
wire protobuf -> mapping helpers -> store entities -> components
```

### Aggregate dashboard session vs run sessions

The manager must still subscribe to:

- `dashboard` aggregate session for run list changes.
- selected `runId` session for per-run details.

Hydration buffering should be session-aware if both subscriptions can emit snapshots concurrently. The current single `hydrated` boolean may be too coarse once generated frame handling is fixed. Consider:

```ts
private hydratedSessions = new Set<string>();
private pendingBySession = new Map<string, UiEventFrame[]>();
```

This avoids a dashboard snapshot accidentally flushing per-run events before the selected run snapshot has been applied.

### HTTP snapshots are a separate contract

`GET /api/dashboard/sessions/{id}` currently returns a JSON snapshot with lowerCamel payloads, not `Any` wrappers. This guide targets the WebSocket path. Do not break HTTP consumers unless a separate migration says to make HTTP snapshots protobuf-shaped too.

### Unknown payloads

Unknown `UiEventFrame.name` or `SnapshotEntity.kind` should be:

- recorded in debug events/logging,
- ignored by the core reducer,
- not coerced into incorrect entity types.

### Backend compatibility

The backend route shape stays the same (`/api/dashboard/ws`), but client messages change from legacy `{type: ...}` to protobuf JSON oneof frames. This is a breaking change for any current frontend that is actually using the legacy message shape. Coordinate deployment so frontend and backend are updated together.

## Recommended commit plan

1. **Docs/design commit**
   - Add this implementation guide and diary.
2. **Codegen commit**
   - Add sessionstream transport TS mirror.
   - Restore dashboard generated TS.
   - Update generated artifact docs.
3. **Frontend decoder commit**
   - Add `protobuf.ts`, `snapshotMapping.ts`, `uiEventMapping.ts`, tests.
4. **Frontend manager commit**
   - Rewrite `wsManager.ts` to generated `ServerFrame`/`ClientFrame`.
   - Remove/reduce legacy transport types.
5. **Validation/integration commit**
   - Add backend WS wire-shape tests if missing.
   - Update MSW/Storybook/debug docs if needed.

## Acceptance checklist

- [ ] `web/src/pb/external/sessionstream/transport_pb.ts` exists and is generated from `sessionstream.v1.transport.proto`.
- [ ] `web/src/pb/proto/claw/dashboard/v1/dashboard_pb.ts` exists and is generated from `proto/claw/dashboard/v1/dashboard.proto`.
- [ ] `web/src/ws/wsManager.ts` decodes `ServerFrameSchema` and switches on `frame.frame.case`.
- [ ] Subscribe/unsubscribe/ping frames are encoded with generated `ClientFrameSchema`.
- [ ] UI events are unpacked with `anyUnpack(frame.payload, SpecificUpsertSchema)`.
- [ ] Snapshot entities are unpacked with `anyUnpack(entity.payload, SpecificEntitySchema)`.
- [ ] Legacy `{type: "subscribe"}` and `{type: "ui-event"}` assumptions are removed from the dashboard WS path.
- [ ] `bigint` ordinals/timestamps are converted at the mapper boundary.
- [ ] Frontend tests cover subscribe encoding, UI event decoding, and snapshot decoding with `@type` payload fixtures.
- [ ] Backend tests assert sessionstream protobuf JSON frame shape and `Any` type URLs.
- [ ] `buf lint`, `buf generate`, `go test ./...`, and `cd web && pnpm typecheck` pass.
