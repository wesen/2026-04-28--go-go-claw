import { RunCard } from '../../molecules';
import type { ClawRunEntity } from '@/types';
import './RunList.css';

export interface RunListProps {
  runs: ClawRunEntity[];
  selectedRunId: string | null;
  onSelectRun: (runId: string) => void;
}

export function RunList({ runs, selectedRunId, onSelectRun }: RunListProps) {
  return (
    <div className="run-list">
      <h3 className="run-list__heading">Runs</h3>
      {runs.length === 0 && <p className="run-list__empty">No runs yet</p>}
      {runs.map((run) => (
        <RunCard key={run.runId} run={run} selected={run.runId === selectedRunId} onClick={() => onSelectRun(run.runId)} />
      ))}
    </div>
  );
}
