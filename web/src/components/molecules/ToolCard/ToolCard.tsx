import { StatusDot } from '../../atoms';
import { CollapsibleCode } from '../../atoms';
import { RunStatusPill } from '../RunStatusPill';
import type { ClawToolExecutionEntity } from '@/types';
import './ToolCard.css';

export interface ToolCardProps {
  payload: ClawToolExecutionEntity;
}

export function ToolCard({ payload }: ToolCardProps) {
  const duration = payload.durationMs ? `${(payload.durationMs / 1000).toFixed(1)}s` : '';

  return (
    <div className="tool-card">
      <div className="tool-card__header">
        <StatusDot status={payload.status || 'idle'} size={7} />
        <span className="tool-card__name">{payload.toolName || 'unknown'}</span>
        <RunStatusPill status={payload.status || 'idle'} />
        {duration && <span className="tool-card__duration">{duration}</span>}
      </div>
      {payload.input && (
        <>
          <div className="tool-card__section-label">Input</div>
          <CollapsibleCode code={formatJson(payload.input)} />
        </>
      )}
      {payload.result && (
        <>
          <div className="tool-card__section-label">Result</div>
          <CollapsibleCode code={formatJson(payload.result)} />
        </>
      )}
    </div>
  );
}

function formatJson(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}
