import { anyUnpack } from '@bufbuild/protobuf/wkt';
import type { SnapshotEntity as ProtoSnapshotEntity, SnapshotFrame } from '@/pb/external/sessionstream/transport_pb';
import {
  ClawBashExecutionEntitySchema,
  type ClawBashExecutionEntity,
  ClawMessageEntitySchema,
  type ClawMessageEntity,
  ClawRawFrameEntitySchema,
  type ClawRawFrameEntity,
  ClawRunEntitySchema,
  type ClawRunEntity,
  ClawThinkingEntitySchema,
  type ClawThinkingEntity,
  ClawToolExecutionEntitySchema,
  type ClawToolExecutionEntity,
} from '@/pb/proto/claw/dashboard/v1/dashboard_pb';
import type { EntityKind, TimelineEntity } from '@/types';
import { numberFromBigInt } from './protobuf';

export function runPayload(run: ClawRunEntity): Record<string, unknown> {
  return {
    runId: run.runId,
    inputDbPath: run.inputDbPath,
    outputDbPath: run.outputDbPath,
    agentImage: run.agentImage,
    status: run.status,
    error: run.error,
    startedAtMs: numberFromBigInt(run.startedAtMs),
    finishedAtMs: numberFromBigInt(run.finishedAtMs),
    durationMs: numberFromBigInt(run.durationMs),
    prompt: run.prompt,
  };
}

export function messagePayload(message: ClawMessageEntity): Record<string, unknown> {
  return {
    messageId: message.messageId,
    runId: message.runId,
    role: message.role,
    text: message.text,
    streaming: message.streaming,
    finishReason: message.finishReason,
    parentMessageId: message.parentMessageId,
    createdAtMs: numberFromBigInt(message.createdAtMs),
    updatedAtMs: numberFromBigInt(message.updatedAtMs),
  };
}

export function toolExecutionPayload(toolExecution: ClawToolExecutionEntity): Record<string, unknown> {
  return {
    toolCallId: toolExecution.toolCallId,
    runId: toolExecution.runId,
    toolName: toolExecution.toolName,
    input: toolExecution.input,
    result: toolExecution.result,
    status: toolExecution.status,
    startedAtMs: numberFromBigInt(toolExecution.startedAtMs),
    finishedAtMs: numberFromBigInt(toolExecution.finishedAtMs),
    durationMs: numberFromBigInt(toolExecution.durationMs),
  };
}

export function bashExecutionPayload(bashExecution: ClawBashExecutionEntity): Record<string, unknown> {
  return {
    executionId: bashExecution.executionId,
    runId: bashExecution.runId,
    command: bashExecution.command,
    output: bashExecution.output,
    exitCode: bashExecution.exitCode,
    executedAtMs: numberFromBigInt(bashExecution.executedAtMs),
  };
}

export function thinkingPayload(thinking: ClawThinkingEntity): Record<string, unknown> {
  return {
    messageId: thinking.messageId,
    runId: thinking.runId,
    text: thinking.text,
    streaming: thinking.streaming,
    parentMessageId: thinking.parentMessageId,
  };
}

export function rawFramePayload(rawFrame: ClawRawFrameEntity): Record<string, unknown> {
  return {
    frameId: rawFrame.frameId,
    runId: rawFrame.runId,
    frameType: rawFrame.frameType,
    rawJson: rawFrame.rawJson,
    observedAtMs: numberFromBigInt(rawFrame.observedAtMs),
  };
}

export function entity(kind: EntityKind, id: string, payload: Record<string, unknown>, tombstone = false): TimelineEntity {
  return { kind, id, tombstone, payload };
}

export function runEntity(run: ClawRunEntity, tombstone = false): TimelineEntity {
  return entity('ClawRun', run.runId, runPayload(run), tombstone);
}

export function messageEntity(message: ClawMessageEntity, tombstone = false): TimelineEntity {
  return entity('ClawMessage', message.messageId, messagePayload(message), tombstone);
}

export function toolExecutionEntity(toolExecution: ClawToolExecutionEntity, tombstone = false): TimelineEntity {
  return entity('ClawToolExecution', toolExecution.toolCallId, toolExecutionPayload(toolExecution), tombstone);
}

export function bashExecutionEntity(bashExecution: ClawBashExecutionEntity, tombstone = false): TimelineEntity {
  return entity('ClawBashExecution', bashExecution.executionId, bashExecutionPayload(bashExecution), tombstone);
}

export function thinkingEntity(thinking: ClawThinkingEntity, tombstone = false): TimelineEntity {
  return entity('ClawThinking', thinking.messageId, thinkingPayload(thinking), tombstone);
}

export function rawFrameEntity(rawFrame: ClawRawFrameEntity, tombstone = false): TimelineEntity {
  return entity('ClawRawFrame', rawFrame.frameId, rawFramePayload(rawFrame), tombstone);
}

export function parseSnapshotEntity(snapshotEntity: ProtoSnapshotEntity): TimelineEntity | null {
  switch (snapshotEntity.kind) {
    case 'ClawRun': {
      const payload = snapshotEntity.payload ? anyUnpack(snapshotEntity.payload, ClawRunEntitySchema) : undefined;
      return payload ? runEntity(payload, snapshotEntity.tombstone) : null;
    }
    case 'ClawMessage': {
      const payload = snapshotEntity.payload ? anyUnpack(snapshotEntity.payload, ClawMessageEntitySchema) : undefined;
      return payload ? messageEntity(payload, snapshotEntity.tombstone) : null;
    }
    case 'ClawToolExecution': {
      const payload = snapshotEntity.payload ? anyUnpack(snapshotEntity.payload, ClawToolExecutionEntitySchema) : undefined;
      return payload ? toolExecutionEntity(payload, snapshotEntity.tombstone) : null;
    }
    case 'ClawBashExecution': {
      const payload = snapshotEntity.payload ? anyUnpack(snapshotEntity.payload, ClawBashExecutionEntitySchema) : undefined;
      return payload ? bashExecutionEntity(payload, snapshotEntity.tombstone) : null;
    }
    case 'ClawThinking': {
      const payload = snapshotEntity.payload ? anyUnpack(snapshotEntity.payload, ClawThinkingEntitySchema) : undefined;
      return payload ? thinkingEntity(payload, snapshotEntity.tombstone) : null;
    }
    case 'ClawRawFrame': {
      const payload = snapshotEntity.payload ? anyUnpack(snapshotEntity.payload, ClawRawFrameEntitySchema) : undefined;
      return payload ? rawFrameEntity(payload, snapshotEntity.tombstone) : null;
    }
    default:
      return null;
  }
}

export function parseSnapshotEntities(frame: SnapshotFrame): TimelineEntity[] {
  return frame.entities
    .map((snapshotEntity) => parseSnapshotEntity(snapshotEntity))
    .filter((snapshotEntity): snapshotEntity is TimelineEntity => snapshotEntity !== null && snapshotEntity.id !== '');
}
