import { toJson } from '@bufbuild/protobuf';
import { anyUnpack } from '@bufbuild/protobuf/wkt';
import type { ServerFrame, UiEventFrame } from '@/pb/external/sessionstream/transport_pb';
import {
  ClawBashExecutionUpsertSchema,
  ClawMessageUpsertSchema,
  ClawRawFrameUpsertSchema,
  ClawRunListChangedSchema,
  ClawRunUpsertSchema,
  ClawThinkingUpsertSchema,
  ClawToolExecutionUpsertSchema,
} from '@/pb/proto/claw/dashboard/v1/dashboard_pb';
import { numberFromBigInt, protobufRegistry } from './protobuf';

export type DebugFrame = { name: string; ordinal: number; payload: string };

export function debugFrameFromServerFrame(frame: ServerFrame): DebugFrame | null {
  switch (frame.frame.case) {
    case 'hello':
      return { name: 'hello', ordinal: 0, payload: frame.frame.value.connectionId };
    case 'snapshot':
      return {
        name: 'snapshot',
        ordinal: numberFromBigInt(frame.frame.value.snapshotOrdinal),
        payload: `${frame.frame.value.sessionId}:${frame.frame.value.entities.length}`,
      };
    case 'subscribed':
      return {
        name: 'subscribed',
        ordinal: numberFromBigInt(frame.frame.value.sinceSnapshotOrdinal),
        payload: frame.frame.value.sessionId,
      };
    case 'unsubscribed':
      return { name: 'unsubscribed', ordinal: 0, payload: frame.frame.value.sessionId };
    case 'uiEvent':
      return debugFrameFromUIEvent(frame.frame.value);
    case 'error':
      return { name: 'error', ordinal: 0, payload: frame.frame.value.message || frame.frame.value.code };
    case 'ping':
      return { name: 'ping', ordinal: 0, payload: frame.frame.value.nonce };
    case 'pong':
      return { name: 'pong', ordinal: 0, payload: frame.frame.value.nonce };
    default:
      return null;
  }
}

export function debugFrameFromUIEvent(frame: UiEventFrame): DebugFrame {
  return {
    name: frame.name,
    ordinal: numberFromBigInt(frame.eventOrdinal),
    payload: JSON.stringify(debugPayload(frame)).slice(0, 200),
  };
}

function debugPayload(frame: UiEventFrame): unknown {
  switch (frame.name) {
    case 'ClawRunUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRunUpsertSchema) : undefined;
      return payload ? toJson(ClawRunUpsertSchema, payload, { registry: protobufRegistry }) : { payloadType: frame.payload?.typeUrl };
    }
    case 'ClawMessageUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawMessageUpsertSchema) : undefined;
      return payload ? toJson(ClawMessageUpsertSchema, payload, { registry: protobufRegistry }) : { payloadType: frame.payload?.typeUrl };
    }
    case 'ClawToolExecutionUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawToolExecutionUpsertSchema) : undefined;
      return payload ? toJson(ClawToolExecutionUpsertSchema, payload, { registry: protobufRegistry }) : { payloadType: frame.payload?.typeUrl };
    }
    case 'ClawBashExecutionUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawBashExecutionUpsertSchema) : undefined;
      return payload ? toJson(ClawBashExecutionUpsertSchema, payload, { registry: protobufRegistry }) : { payloadType: frame.payload?.typeUrl };
    }
    case 'ClawThinkingUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawThinkingUpsertSchema) : undefined;
      return payload ? toJson(ClawThinkingUpsertSchema, payload, { registry: protobufRegistry }) : { payloadType: frame.payload?.typeUrl };
    }
    case 'ClawRawFrameUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRawFrameUpsertSchema) : undefined;
      return payload ? toJson(ClawRawFrameUpsertSchema, payload, { registry: protobufRegistry }) : { payloadType: frame.payload?.typeUrl };
    }
    case 'ClawRunListChanged': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRunListChangedSchema) : undefined;
      return payload ? toJson(ClawRunListChangedSchema, payload, { registry: protobufRegistry }) : { payloadType: frame.payload?.typeUrl };
    }
    default:
      return { payloadType: frame.payload?.typeUrl };
  }
}
