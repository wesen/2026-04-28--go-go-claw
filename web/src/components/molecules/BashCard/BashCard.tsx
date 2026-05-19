import { CollapsibleCode, Timestamp } from '../../atoms';
import type { ClawBashExecutionEntity } from '@/types';
import './BashCard.css';

export interface BashCardProps {
  payload: ClawBashExecutionEntity;
}

export function BashCard({ payload }: BashCardProps) {
  const exitOk = payload.exitCode === 0;

  return (
    <div className="bash-card">
      <div className="bash-card__header">
        <span className="bash-card__label">Bash</span>
        {payload.executedAtMs ? <Timestamp ms={payload.executedAtMs} format="datetime" /> : null}
        {payload.exitCode !== undefined && payload.exitCode !== 0 && (
          <span className="bash-card__exit" data-err>exit {payload.exitCode}</span>
        )}
        {payload.exitCode === 0 && (
          <span className="bash-card__exit" data-ok>exit 0</span>
        )}
      </div>
      {payload.command && (
        <div className="bash-card__command">$ {payload.command}</div>
      )}
      {payload.output && <CollapsibleCode code={payload.output} />}
    </div>
  );
}
