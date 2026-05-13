import { RunCard, StartRunForm } from '../../molecules';
import { Timeline } from '../Timeline';
import { RunHeader } from '../RunHeader';
import { StatusDot } from '../../atoms';
import type { ClawRunEntity, TimelineEntity, StartRunRequest } from '@/types';
import './DashboardShell.css';

export interface DashboardShellProps {
  runs: ClawRunEntity[];
  selectedRunId: string | null;
  selectedRun: ClawRunEntity | null;
  timelineEntities: TimelineEntity[];
  wsStatus: 'disconnected' | 'connecting' | 'connected' | 'hydrated' | 'error' | 'closed';
  showRawFrames: boolean;
  onSelectRun: (runId: string) => void;
  onStartRun: (req: StartRunRequest) => void;
  onToggleRawFrames: () => void;
}

export function DashboardShell({
  runs,
  selectedRunId,
  selectedRun,
  timelineEntities,
  wsStatus,
  showRawFrames,
  onSelectRun,
  onStartRun,
  onToggleRawFrames,
}: DashboardShellProps) {
  return (
    <div className="dashboard-shell">
      <div className="dashboard-shell__sidebar">
        <h3 className="dashboard-shell__heading">Claw Dashboard</h3>
        <StartRunForm onSubmit={onStartRun} disabled={wsStatus === 'disconnected'} />
        {runs.length === 0 && <p style={{ color: '#6b7280', fontSize: 13 }}>No runs yet</p>}
        {runs.map((run) => (
          <RunCard key={run.runId} run={run} selected={run.runId === selectedRunId} onClick={() => onSelectRun(run.runId)} />
        ))}
      </div>
      <div className="dashboard-shell__main">
        {selectedRun ? (
          <>
            <RunHeader run={selectedRun} />
            <Timeline entities={timelineEntities} showRawFrames={showRawFrames} />
            <button type="button" onClick={onToggleRawFrames} style={{ fontSize: 11, color: '#6b7280', background: 'none', border: '1px solid #374151', borderRadius: 4, padding: '2px 8px', cursor: 'pointer', marginTop: 8 }}>
              {showRawFrames ? 'Hide raw frames' : 'Show raw frames'}
            </button>
          </>
        ) : (
          <div className="dashboard-shell__empty">Select a run to view its timeline</div>
        )}
      </div>
      <div className="dashboard-shell__statusbar">
        <StatusDot status={wsStatus === 'hydrated' ? 'running' : wsStatus === 'connected' ? 'starting' : 'idle'} />
        <span>WS: {wsStatus}</span>
      </div>
    </div>
  );
}
