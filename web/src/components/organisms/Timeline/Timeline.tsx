import { MessageCard } from '../../molecules/MessageCard';
import { ThinkingCard } from '../../molecules/ThinkingCard';
import { ToolCard } from '../../molecules/ToolCard';
import { BashCard } from '../../molecules/BashCard';
import { RawFrameCard } from '../../molecules/RawFrameCard';
import type { TimelineEntity, EntityKind } from '@/types';
import './Timeline.css';

const RENDER_ORDER: EntityKind[] = ['ClawThinking', 'ClawMessage', 'ClawToolExecution', 'ClawBashExecution', 'ClawRawFrame'];

export interface TimelineProps {
  entities: TimelineEntity[];
  showRawFrames?: boolean;
  showEntityIds?: boolean;
}

export function Timeline({ entities, showRawFrames = false, showEntityIds = false }: TimelineProps) {
  const visible = entities.filter((e) => {
    if (e.kind === 'ClawRawFrame' && !showRawFrames) return false;
    if (isDuplicateToolResultMessage(e)) return false;
    return true;
  });

  return (
    <div className="timeline">
      {visible.length === 0 && <div className="timeline__empty">No events yet for this run</div>}
      {visible.map((e) => (
        <div key={`${e.kind}:${e.id}`} className="timeline__item">
          <TimelineItem entity={e} />
          {showEntityIds ? <TimelineEntityMeta entity={e} /> : null}
        </div>
      ))}
    </div>
  );
}

function isDuplicateToolResultMessage(entity: TimelineEntity): boolean {
  if (entity.kind !== 'ClawMessage') return false;
  const role = entity.payload?.role;
  return typeof role === 'string' && role.toLowerCase().replace(/[^a-z]/g, '') === 'toolresult';
}

function TimelineItem({ entity }: { entity: TimelineEntity }) {
  switch (entity.kind) {
    case 'ClawMessage':
      return <MessageCard payload={entity.payload as any} />;
    case 'ClawThinking':
      return <ThinkingCard payload={entity.payload as any} />;
    case 'ClawToolExecution':
      return <ToolCard payload={entity.payload as any} />;
    case 'ClawBashExecution':
      return <BashCard payload={entity.payload as any} />;
    case 'ClawRawFrame':
      return <RawFrameCard payload={entity.payload as any} />;
    default:
      return null;
  }
}

function TimelineEntityMeta({ entity }: { entity: TimelineEntity }) {
  const payload = entity.payload ?? {};
  const ids = entityDebugIds(entity, payload);
  const ordinal = ordinalRange(entity);
  const label = [entity.kind, entity.id, ordinal, ...ids].filter(Boolean).join(' | ');

  return (
    <div className="timeline__entity-meta" aria-label="Timeline entity metadata">
      <span className="timeline__entity-meta-label">entity</span>
      <code>{entity.kind}/{entity.id}</code>
      {ordinal ? <code>{ordinal}</code> : null}
      {ids.map((id) => <code key={id}>{id}</code>)}
      <button type="button" className="timeline__entity-meta-copy" onClick={() => void navigator.clipboard?.writeText(label)}>
        Copy ID
      </button>
    </div>
  );
}

function ordinalRange(entity: TimelineEntity): string {
  const first = entity.firstOrdinal;
  const last = entity.lastOrdinal;
  if (first && last && first !== last) return `ord ${first}..${last}`;
  if (first || last) return `ord ${first || last}`;
  return '';
}

function entityDebugIds(entity: TimelineEntity, payload: Record<string, unknown>): string[] {
  const ids: string[] = [];
  if (typeof payload.runId === 'string' && payload.runId) ids.push(`run ${payload.runId}`);
  if (entity.kind === 'ClawToolExecution' && typeof payload.toolCallId === 'string' && payload.toolCallId) {
    ids.push(`toolCall ${payload.toolCallId}`);
  }
  if (entity.kind === 'ClawMessage' && typeof payload.messageId === 'string' && payload.messageId) ids.push(`message ${payload.messageId}`);
  if (entity.kind === 'ClawThinking' && typeof payload.messageId === 'string' && payload.messageId) ids.push(`thinking ${payload.messageId}`);
  if (entity.kind === 'ClawRawFrame' && typeof payload.frameId === 'string' && payload.frameId) ids.push(`frame ${payload.frameId}`);
  return ids;
}
