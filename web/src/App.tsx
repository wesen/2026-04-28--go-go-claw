import React from 'react';
import { Provider } from 'react-redux';
import { store } from './store/store';
import { useAppSelector } from './store/hooks';
import { RunList } from './components/organisms/RunList';
import { Timeline } from './components/organisms/Timeline';
import type { ClawRunEntity, TimelineEntity, EntityKind } from './types';

export function App() {
  const byKind = useAppSelector((s) => s.dashboard.byKind);
  const orderByKind = useAppSelector((s) => s.dashboard.orderByKind);
  const selectedRunId = useAppSelector((s) => s.dashboard.selectedRunId);
  const showRawFrames = useAppSelector((s) => s.dashboard.showRawFrames);
  const wsStatus = useAppSelector((s) => s.dashboard.wsStatus);

  // Derive run list from entity store
  const runIds = orderByKind['ClawRun'] ?? [];
  const runs: ClawRunEntity[] = runIds
    .map((id) => byKind['ClawRun']?.[id]?.payload as unknown as ClawRunEntity | undefined)
    .filter(Boolean) as ClawRunEntity[];

  // Derive timeline entities for selected run
  const timelineEntities: TimelineEntity[] = [];
  if (selectedRunId) {
    const renderOrder: EntityKind[] = ['ClawThinking', 'ClawMessage', 'ClawToolExecution', 'ClawBashExecution', 'ClawRawFrame'];
    for (const kind of renderOrder) {
      const ids = orderByKind[kind] ?? [];
      for (const id of ids) {
        const e = byKind[kind]?.[id];
        if (e && (e.payload?.runId === selectedRunId || id === selectedRunId)) {
          timelineEntities.push(e);
        }
      }
    }
  }

  return (
    <div style={{ display: 'flex', height: '100vh', background: '#0f172a', color: '#e2e8f0' }}>
      <RunList runs={runs} selectedRunId={selectedRunId} onSelectRun={(runId) => {
        (window as any).__clawSelectRun?.(runId);
      }} />
      {selectedRunId ? (
        <Timeline entities={timelineEntities} showRawFrames={showRawFrames} />
      ) : (
        <div style={{ flex: 1, display: 'flex', alignItems: 'center', justifyContent: 'center', color: '#6b7280' }}>
          Select a run to view its timeline
        </div>
      )}
    </div>
  );
}
