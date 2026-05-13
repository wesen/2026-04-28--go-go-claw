import type { EntityKind, TimelineEntity, UIEventFrame } from '@/types';

/**
 * Reduce a UI event frame into one or more timeline entity upserts.
 * The backend projector already accumulates text, thinking, tool output,
 * and bash output. The frontend upserts the authoritative entity payload.
 */
export function reduceUIEvent(frame: UIEventFrame): TimelineEntity[] {
  const name = frame.name;
  const p = frame.payload ?? {};

  switch (name) {
    case 'ClawRunUpsert': {
      const run = asRecord(p.run);
      return [entity('ClawRun', str(run?.runId), run)];
    }

    case 'ClawMessageUpsert': {
      const message = asRecord(p.message);
      return [entity('ClawMessage', str(message?.messageId), message)];
    }

    case 'ClawToolExecutionUpsert': {
      const toolExecution = asRecord(p.toolExecution);
      return [entity('ClawToolExecution', str(toolExecution?.toolCallId), toolExecution)];
    }

    case 'ClawBashExecutionUpsert': {
      const bashExecution = asRecord(p.bashExecution);
      return [entity('ClawBashExecution', str(bashExecution?.executionId), bashExecution)];
    }

    case 'ClawThinkingUpsert': {
      const thinking = asRecord(p.thinking);
      return [entity('ClawThinking', str(thinking?.messageId), thinking)];
    }

    case 'ClawRawFrameUpsert': {
      const rawFrame = asRecord(p.rawFrame);
      return [entity('ClawRawFrame', str(rawFrame?.frameId), rawFrame)];
    }

    case 'ClawRunListChanged': {
      // RunListChanged contains an array of runs, not an upsert of one entity.
      // We upsert each run as a ClawRun entity.
      const runs = Array.isArray(p.runs) ? p.runs : [];
      return runs
        .map((r: unknown) => {
          const run = asRecord(r);
          return entity('ClawRun', str(run?.runId), run);
        })
        .filter((e) => e.id !== '');
    }

    default:
      return [];
  }
}

function entity(kind: EntityKind | string, id: string, payload: Record<string, unknown> | null): TimelineEntity {
  return {
    kind: kind as EntityKind,
    id: id || '',
    tombstone: false,
    payload: payload ?? {},
  };
}

function asRecord(value: unknown): Record<string, unknown> | null {
  if (value && typeof value === 'object' && !Array.isArray(value)) {
    return value as Record<string, unknown>;
  }
  return null;
}

function str(value: unknown): string {
  return typeof value === 'string' ? value : '';
}
