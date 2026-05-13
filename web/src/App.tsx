import { useEffect, useRef, useCallback } from 'react';
import { Provider } from 'react-redux';
import { store } from './store/store';
import { useAppDispatch, useAppSelector } from './store/hooks';
import { DashboardShell } from './components/organisms/DashboardShell';
import { DebugPane } from './components/organisms/DebugPane';
import { wsManager, buildDashboardWsUrl } from './ws/wsManager';
import { dashboardSlice } from './store/dashboardSlice';
import { useGetPresetsQuery, usePreviewPresetMutation, useStartPresetRunMutation } from './services/dashboardApi';
import type { ClawRunEntity, TimelineEntity, EntityKind, StartRunRequest, PresetPreviewResponse } from './types';

const RENDER_ORDER: EntityKind[] = ['ClawThinking', 'ClawMessage', 'ClawToolExecution', 'ClawBashExecution', 'ClawRawFrame'];

function DashboardApp() {
  const dispatch = useAppDispatch();
  const byKind = useAppSelector((s) => s.dashboard.byKind);
  const orderByKind = useAppSelector((s) => s.dashboard.orderByKind);
  const selectedRunId = useAppSelector((s) => s.dashboard.selectedRunId);
  const showRawFrames = useAppSelector((s) => s.dashboard.showRawFrames);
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
    for (const kind of RENDER_ORDER) {
      const ids = orderByKind[kind] ?? [];
      for (const id of ids) {
        const e = byKind[kind]?.[id];
        if (e && (e.payload?.runId === selectedRunId || id === selectedRunId)) {
          timelineEntities.push(e);
        }
      }
    }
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

  return (
    <>
      <DashboardShell
        runs={runs}
        selectedRunId={selectedRunId}
        selectedRun={selectedRun}
        timelineEntities={timelineEntities}
        wsStatus={wsStatus}
        showRawFrames={showRawFrames}
        presets={presets}
        presetsLoading={presetsLoading}
        onSelectRun={handleSelectRun}
        onStartRun={handleStartRun}
        onPreviewPreset={handlePreviewPreset}
        onStartPresetRun={handleStartPresetRun}
        onToggleRawFrames={handleToggleRawFrames}
      />
      {process.env.NODE_ENV === 'development' && debugEvents && debugEvents.length > 0 && (
        <DebugPane events={debugEvents} />
      )}
    </>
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
