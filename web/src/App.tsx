import { useEffect, useRef, useCallback } from 'react';
import { Provider } from 'react-redux';
import { store } from './store/store';
import { useAppDispatch, useAppSelector } from './store/hooks';
import { DashboardShell } from './components/organisms/DashboardShell';
import { DebugPane } from './components/organisms/DebugPane';
import { wsManager, buildDashboardWsUrl } from './ws/wsManager';
import { dashboardSlice } from './store/dashboardSlice';
import { useGetPresetsQuery, usePreviewPresetMutation, useStartPresetRunMutation } from './services/dashboardApi';
import type { ClawRunEntity, TimelineEntity, StartRunRequest, PresetPreviewResponse } from './types';
import './App.css';

const TIE_BREAK_KIND_ORDER: Record<string, number> = {
  ClawThinking: 10,
  ClawMessage: 20,
  ClawToolExecution: 30,
  ClawBashExecution: 40,
  ClawRawFrame: 90,
};

function compareTimelineEntities(a: TimelineEntity, b: TimelineEntity): number {
  const ao = a.firstOrdinal || a.lastOrdinal || 0;
  const bo = b.firstOrdinal || b.lastOrdinal || 0;
  if (ao && bo && ao !== bo) return ao - bo;
  if (ao && !bo) return -1;
  if (!ao && bo) return 1;

  const at = a.sortTimeMs || 0;
  const bt = b.sortTimeMs || 0;
  if (at !== bt) return at - bt;

  return (TIE_BREAK_KIND_ORDER[String(a.kind)] ?? 50) - (TIE_BREAK_KIND_ORDER[String(b.kind)] ?? 50);
}

function DashboardApp() {
  const dispatch = useAppDispatch();
  const byKind = useAppSelector((s) => s.dashboard.byKind);
  const orderByKind = useAppSelector((s) => s.dashboard.orderByKind);
  const selectedRunId = useAppSelector((s) => s.dashboard.selectedRunId);
  const showRawFrames = useAppSelector((s) => s.dashboard.showRawFrames);
  const showEntityIds = useAppSelector((s) => s.dashboard.showEntityIds);
  const wsStatus = useAppSelector((s) => s.dashboard.wsStatus);
  const debugEvents = useAppSelector((s) => s.dashboard.debugEvents);
  const wsRef = useRef(false);

  // Preset data via RTK Query
  const { data: presetsData, isLoading: presetsLoading } = useGetPresetsQuery();
  const [previewPresetMut] = usePreviewPresetMutation();
  const [startPresetRunMut] = useStartPresetRunMutation();
  const presets = presetsData?.presets ?? [];

  // Connect WS on mount
  useEffect(() => {
    if (wsRef.current) return;
    wsRef.current = true;
    const url = buildDashboardWsUrl();
    wsManager.connect(url, dispatch);
    return () => {
      wsManager.disconnect();
      wsRef.current = false;
    };
  }, [dispatch]);

  // Derive run list
  const runIds = orderByKind['ClawRun'] ?? [];
  const runs: ClawRunEntity[] = runIds
    .map((id) => byKind['ClawRun']?.[id]?.payload as unknown as ClawRunEntity | undefined)
    .filter(Boolean) as ClawRunEntity[];

  // Derive selected run entity
  const selectedRun: ClawRunEntity | null = selectedRunId
    ? ((byKind['ClawRun']?.[selectedRunId]?.payload as unknown as ClawRunEntity) ?? null)
    : null;

  // Derive timeline entities for selected run
  const timelineEntities: TimelineEntity[] = [];
  if (selectedRunId) {
    for (const entitiesById of Object.values(byKind)) {
      for (const e of Object.values(entitiesById)) {
        if (e.kind !== 'ClawRun' && !e.tombstone && (e.payload?.runId === selectedRunId || e.id === selectedRunId)) {
          timelineEntities.push(e);
        }
      }
    }
    timelineEntities.sort(compareTimelineEntities);
  }

  const handleSelectRun = useCallback(
    (runId: string) => {
      wsManager.selectRun(runId, dispatch);
    },
    [dispatch],
  );

  const handleStartRun = useCallback(
    (req: StartRunRequest) => {
      // Post to the REST API; WS will receive the resulting events
      fetch('/api/dashboard/sessions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(req),
      }).catch((err) => console.error('Start run failed:', err));
    },
    [],
  );

  const handleToggleRawFrames = useCallback(() => {
    dispatch(dashboardSlice.actions.toggleRawFrames());
  }, [dispatch]);

  const handleToggleEntityIds = useCallback(() => {
    dispatch(dashboardSlice.actions.toggleEntityIds());
  }, [dispatch]);

  const handlePreviewPreset = useCallback(
    async (presetId: string, parameters: Record<string, unknown>): Promise<PresetPreviewResponse | null> => {
      try {
        const result = await previewPresetMut({ presetId, body: { parameters: parameters as any } }).unwrap();
        return result;
      } catch (err) {
        console.error('Preview preset failed:', err);
        return null;
      }
    },
    [previewPresetMut],
  );

  const handleStartPresetRun = useCallback(
    async (presetId: string, parameters: Record<string, unknown>) => {
      try {
        const result = await startPresetRunMut({ presetId, body: { parameters: parameters as any } }).unwrap();
        // Select the new run and subscribe via WS
        if (result.runId) {
          wsManager.selectRun(result.runId, dispatch);
        }
      } catch (err) {
        console.error('Start preset run failed:', err);
      }
    },
    [startPresetRunMut, dispatch],
  );

  const debugOpen = process.env.NODE_ENV === 'development' && debugEvents && debugEvents.length > 0;

  return (
    <div className="dashboard-app-layout" data-debug-open={debugOpen || undefined}>
      <DashboardShell
        runs={runs}
        selectedRunId={selectedRunId}
        selectedRun={selectedRun}
        timelineEntities={timelineEntities}
        wsStatus={wsStatus}
        showRawFrames={showRawFrames}
        showEntityIds={showEntityIds}
        presets={presets}
        presetsLoading={presetsLoading}
        onSelectRun={handleSelectRun}
        onStartRun={handleStartRun}
        onPreviewPreset={handlePreviewPreset}
        onStartPresetRun={handleStartPresetRun}
        onToggleRawFrames={handleToggleRawFrames}
        onToggleEntityIds={handleToggleEntityIds}
      />
      {debugOpen && (
        <DebugPane events={debugEvents} />
      )}
    </div>
  );
}

export function App() {
  return (
    <Provider store={store}>
      <div data-widget="hypercard" className="theme-macos1">
        <DashboardApp />
      </div>
    </Provider>
  );
}
