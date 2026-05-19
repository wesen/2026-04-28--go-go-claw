import { anyUnpack } from '@bufbuild/protobuf/wkt';
import type { UiEventFrame } from '@/pb/external/sessionstream/transport_pb';
import {
  ClawBashExecutionUpsertSchema,
  ClawMessageUpsertSchema,
  ClawRawFrameUpsertSchema,
  ClawRunListChangedSchema,
  ClawRunUpsertSchema,
  ClawThinkingUpsertSchema,
  ClawToolExecutionUpsertSchema,
} from '@/pb/proto/claw/dashboard/v1/dashboard_pb';
import type { TimelineEntity } from '@/types';
import {
  bashExecutionEntity,
  messageEntity,
  rawFrameEntity,
  runEntity,
  thinkingEntity,
  toolExecutionEntity,
} from './snapshotMapping';

export function parseUIEventEntities(frame: UiEventFrame): TimelineEntity[] {
  switch (frame.name) {
    case 'ClawRunUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRunUpsertSchema) : undefined;
      return payload?.run ? [runEntity(payload.run)] : [];
    }
    case 'ClawMessageUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawMessageUpsertSchema) : undefined;
      return payload?.message ? [messageEntity(payload.message)] : [];
    }
    case 'ClawToolExecutionUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawToolExecutionUpsertSchema) : undefined;
      return payload?.toolExecution ? [toolExecutionEntity(payload.toolExecution)] : [];
    }
    case 'ClawBashExecutionUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawBashExecutionUpsertSchema) : undefined;
      return payload?.bashExecution ? [bashExecutionEntity(payload.bashExecution)] : [];
    }
    case 'ClawThinkingUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawThinkingUpsertSchema) : undefined;
      return payload?.thinking ? [thinkingEntity(payload.thinking)] : [];
    }
    case 'ClawRawFrameUpsert': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRawFrameUpsertSchema) : undefined;
      return payload?.rawFrame ? [rawFrameEntity(payload.rawFrame)] : [];
    }
    case 'ClawRunListChanged': {
      const payload = frame.payload ? anyUnpack(frame.payload, ClawRunListChangedSchema) : undefined;
      return payload ? payload.runs.map((run) => runEntity(run)).filter((entity) => entity.id !== '') : [];
    }
    default:
      return [];
  }
}
