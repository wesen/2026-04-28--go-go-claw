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
}

export function Timeline({ entities, showRawFrames = false }: TimelineProps) {
  const visible = entities.filter((e) => {
    if (e.kind === 'ClawRawFrame' && !showRawFrames) return false;
    return true;
  });

  return (
    <div className="timeline">
      {visible.length === 0 && <div className="timeline__empty">No events yet for this run</div>}
      {visible.map((e) => (
        <TimelineItem key={`${e.kind}:${e.id}`} entity={e} />
      ))}
    </div>
  );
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
