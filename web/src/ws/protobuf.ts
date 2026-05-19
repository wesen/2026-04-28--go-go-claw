import { create, createRegistry, fromJson, toJson, type JsonValue } from '@bufbuild/protobuf';
import {
  ClientFrameSchema,
  ServerFrameSchema,
  type ServerFrame,
} from '@/pb/external/sessionstream/transport_pb';
import {
  ClawBashExecutionEntitySchema,
  ClawBashExecutionUpsertSchema,
  ClawMessageEntitySchema,
  ClawMessageUpsertSchema,
  ClawRawFrameEntitySchema,
  ClawRawFrameUpsertSchema,
  ClawRunEntitySchema,
  ClawRunListChangedSchema,
  ClawRunUpsertSchema,
  ClawThinkingEntitySchema,
  ClawThinkingUpsertSchema,
  ClawToolExecutionEntitySchema,
  ClawToolExecutionUpsertSchema,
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
