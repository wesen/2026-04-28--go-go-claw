import { RunExportMenu, RunStatusPill } from '../../molecules';
import { Timestamp } from '../../atoms';
import type { ClawRunEntity } from '@/types';
import './RunHeader.css';

export interface RunHeaderProps {
  run: ClawRunEntity;
}

export function RunHeader({ run }: RunHeaderProps) {
  return (
    <div className="run-header">
      <div className="run-header__topline">
        <div className="run-header__prompt">{(run.prompt || run.runId).slice(0, 120)}</div>
        <RunExportMenu runId={run.runId} />
      </div>
      <div className="run-header__meta">
        <RunStatusPill status={run.status || 'idle'} />
        {run.inputDbPath && <span>Input: {run.inputDbPath}</span>}
        {run.outputDbPath && <span>Output: {run.outputDbPath}</span>}
        {run.startedAtMs ? <Timestamp ms={run.startedAtMs} /> : null}
        {run.error && <span className="run-header__error">Error: {run.error}</span>}
      </div>
    </div>
  );
}
