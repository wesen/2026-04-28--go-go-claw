import { StatusDot } from '../../atoms';
import type { ClawRunEntity } from '@/types';
import './RunCard.css';

export interface RunCardProps {
  run: ClawRunEntity;
  selected?: boolean;
  onClick?: () => void;
}

export function RunCard({ run, selected, onClick }: RunCardProps) {
  const promptPreview = (run.prompt ?? '').slice(0, 60) || run.runId;

  return (
    <div className="run-card" data-selected={selected || undefined} onClick={onClick}>
      <div className="run-card__row">
        <StatusDot status={run.status || 'idle'} size={8} />
        <span style={{ fontSize: 12, fontWeight: 600, color: '#e2e8f0' }}>{run.status || 'idle'}</span>
        {run.durationMs ? <span className="run-card__duration">{(run.durationMs / 1000).toFixed(1)}s</span> : null}
      </div>
      <div className="run-card__prompt">{promptPreview}</div>
    </div>
  );
}
