import { StatusDot } from '../../atoms';
import { CollapsibleCode, Timestamp } from '../../atoms';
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
        {payload.startedAtMs ? <Timestamp ms={payload.startedAtMs} format="datetime" /> : null}
        {payload.finishedAtMs ? <span className="tool-card__range-end">→ <Timestamp ms={payload.finishedAtMs} /></span> : null}
        {duration && <span className="tool-card__duration">{duration}</span>}
      </div>
      {payload.input && (
        <>
          <div className="tool-card__section-label">Arguments</div>
          <CollapsibleCode code={formatJson(payload.input)} />
        </>
      )}
      {payload.result && (
        <>
          <div className="tool-card__section-label">{payload.status === 'running' ? 'Partial result' : 'Result'}</div>
          <CollapsibleCode code={formatToolResult(payload.result)} />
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

function formatToolResult(raw: string): string {
  try {
    const parsed = JSON.parse(raw);
    const content = parsed?.content;
    if (Array.isArray(content)) {
      const text = content
        .filter((block) => block?.type === 'text' && typeof block.text === 'string')
        .map((block) => block.text)
        .join('\n');
      if (text) return text;
    }
    return JSON.stringify(parsed, null, 2);
  } catch {
    return raw;
  }
}
