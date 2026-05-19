import { useState, useCallback, useMemo } from 'react';
import { RunCard, ScenarioCard } from '../../molecules';
import { ParameterField } from '../../molecules';
import { Timeline } from '../Timeline';
import { RunHeader } from '../RunHeader';
import { PresetPreview } from '../PresetPreview';
import { StatusDot } from '../../atoms';
import type {
  ClawRunEntity,
  TimelineEntity,
  StartRunRequest,
  PresetSummary,
  PresetPreviewResponse,
  ParameterSpec,
} from '@/types';
import { buildInitialValues } from '@/types';
import { clearStreamDebugEntries, downloadFrontendDebugJSON, getStreamDebugEntries, streamDebugEnabled, toggleStreamDebug } from '@/ws/streamDebug';
import './DashboardShell.css';

export interface DashboardShellProps {
  runs: ClawRunEntity[];
  selectedRunId: string | null;
  selectedRun: ClawRunEntity | null;
  timelineEntities: TimelineEntity[];
  wsStatus: 'disconnected' | 'connecting' | 'connected' | 'hydrated' | 'error' | 'closed';
  showRawFrames: boolean;
  showEntityIds: boolean;
  presets: PresetSummary[];
  presetsLoading?: boolean;
  onSelectRun: (runId: string) => void;
  onStartRun: (req: StartRunRequest) => void;
  onPreviewPreset?: (presetId: string, parameters: Record<string, unknown>) => Promise<PresetPreviewResponse | null>;
  onStartPresetRun?: (presetId: string, parameters: Record<string, unknown>) => Promise<void>;
  onToggleRawFrames: () => void;
  onToggleEntityIds: () => void;
}

export function DashboardShell({
  runs,
  selectedRunId,
  selectedRun,
  timelineEntities,
  wsStatus,
  showRawFrames,
  showEntityIds,
  presets,
  presetsLoading = false,
  onSelectRun,
  onStartRun,
  onPreviewPreset,
  onStartPresetRun,
  onToggleRawFrames,
  onToggleEntityIds,
}: DashboardShellProps) {
  // ─── Preset launcher state ──────────────────────────────────────────
  const [selectedPresetId, setSelectedPresetId] = useState<string | null>(null);
  const [parameterValues, setParameterValues] = useState<Record<string, unknown>>({});
  const [preview, setPreview] = useState<PresetPreviewResponse | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [startLoading, setStartLoading] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [streamDebugOn, setStreamDebugOn] = useState(() => streamDebugEnabled());
  const [streamDebugCount, setStreamDebugCount] = useState(() => getStreamDebugEntries().length);

  const selectedPreset = useMemo(
    () => presets.find((p) => p.id === selectedPresetId) ?? null,
    [presets, selectedPresetId],
  );

  // Group presets by category for sidebar
  const categories = useMemo(() => {
    const map = new Map<string, PresetSummary[]>();
    for (const p of presets) {
      const existing = map.get(p.category) ?? [];
      existing.push(p);
      map.set(p.category, existing);
    }
    return Array.from(map.entries());
  }, [presets]);

  const handleSelectPreset = useCallback(
    (id: string) => {
      if (id === selectedPresetId) return;
      setSelectedPresetId(id);
      setPreview(null);
      setErrors({});
      // If a run was selected, deselect it so the form shows
      const preset = presets.find((p) => p.id === id);
      if (preset) {
        setParameterValues(buildInitialValues(preset.parameters));
      }
    },
    [presets, selectedPresetId],
  );

  const handleParamChange = useCallback((name: string, value: unknown) => {
    setParameterValues((prev) => ({ ...prev, [name]: value }));
    setErrors((prev) => {
      const next = { ...prev };
      delete next[name];
      return next;
    });
  }, []);

  const handlePreview = useCallback(async () => {
    if (!selectedPresetId || !onPreviewPreset) return;
    const preset = presets.find((p) => p.id === selectedPresetId);
    if (!preset) return;

    const newErrors: Record<string, string> = {};
    for (const p of preset.parameters) {
      if (p.required) {
        const val = parameterValues[p.name];
        if (val === '' || val === undefined || val === null) {
          newErrors[p.name] = `${p.label} is required.`;
        }
      }
    }
    if (Object.keys(newErrors).length > 0) {
      setErrors(newErrors);
      return;
    }

    setPreviewLoading(true);
    try {
      const result = await onPreviewPreset(selectedPresetId, parameterValues);
      setPreview(result);
    } finally {
      setPreviewLoading(false);
    }
  }, [selectedPresetId, parameterValues, presets, onPreviewPreset]);

  const handleToggleStreamDebug = useCallback(() => {
    setStreamDebugOn(toggleStreamDebug());
    setStreamDebugCount(getStreamDebugEntries().length);
  }, []);

  const handleDownloadStreamDebug = useCallback(() => {
    downloadFrontendDebugJSON(selectedRunId);
    setStreamDebugCount(getStreamDebugEntries().length);
  }, [selectedRunId]);

  const handleClearStreamDebug = useCallback(() => {
    clearStreamDebugEntries();
    setStreamDebugCount(0);
  }, []);

  const handleStart = useCallback(async () => {
    if (!selectedPresetId || !onStartPresetRun) return;
    setStartLoading(true);
    try {
      await onStartPresetRun(selectedPresetId, parameterValues);
    } finally {
      setStartLoading(false);
    }
  }, [selectedPresetId, parameterValues, onStartPresetRun]);

  // Determine what to show in main area
  const showPresetForm = selectedPreset && !selectedRun;

  return (
    <div className="dashboard-shell">
      <div className="dashboard-shell__sidebar">
        <h3 className="dashboard-shell__heading">Claw Dashboard</h3>

        {/* Scenario catalog in sidebar */}
        {presetsLoading ? (
          <span className="dashboard-shell__empty-text">Loading scenarios…</span>
        ) : (
          categories.map(([category, items]) => (
            <div key={category} className="dashboard-shell__preset-category">
              <h4 className="dashboard-shell__preset-category-heading">
                {category.charAt(0).toUpperCase() + category.slice(1)}
              </h4>
              {items.map((preset) => (
                <ScenarioCard
                  key={preset.id}
                  preset={preset}
                  selected={preset.id === selectedPresetId}
                  onSelect={handleSelectPreset}
                />
              ))}
            </div>
          ))
        )}

        {/* Run list */}
        {runs.length === 0 && !presetsLoading && <p className="dashboard-shell__empty-text">No runs yet</p>}
        {runs.map((run) => (
          <RunCard
            key={run.runId}
            run={run}
            selected={run.runId === selectedRunId}
            onClick={() => onSelectRun(run.runId)}
          />
        ))}
      </div>

      <div className="dashboard-shell__main">
        {selectedRun ? (
          <>
            <RunHeader run={selectedRun} />
            <Timeline entities={timelineEntities} showRawFrames={showRawFrames} showEntityIds={showEntityIds} />
            <div className="dashboard-shell__timeline-controls" aria-label="Timeline developer controls">
              <button
                type="button"
                data-part="btn"
                onClick={onToggleEntityIds}
                className="dashboard-shell__toggle-raw"
              >
                {showEntityIds ? 'Hide timeline entity IDs' : 'Developer: show timeline entity IDs'}
              </button>
              <button
                type="button"
                data-part="btn"
                onClick={onToggleRawFrames}
                className="dashboard-shell__toggle-raw"
              >
                {showRawFrames ? 'Hide unmapped RPC frames' : 'Developer: show unmapped RPC frames'}
              </button>
              <button
                type="button"
                data-part="btn"
                onClick={handleToggleStreamDebug}
                className="dashboard-shell__toggle-raw"
              >
                {streamDebugOn ? 'Disable frontend stream recording' : 'Enable frontend stream recording'}
              </button>
              <button
                type="button"
                data-part="btn"
                onClick={handleDownloadStreamDebug}
                className="dashboard-shell__toggle-raw"
              >
                Download frontend events JSON ({streamDebugCount})
              </button>
              <button
                type="button"
                data-part="btn"
                onClick={handleClearStreamDebug}
                className="dashboard-shell__toggle-raw"
              >
                Clear frontend events
              </button>
            </div>
          </>
        ) : showPresetForm ? (
          <div className="dashboard-shell__preset-form">
            <div className="dashboard-shell__preset-header">
              <h3 className="dashboard-shell__preset-title">{selectedPreset.title}</h3>
              <p className="dashboard-shell__preset-summary">{selectedPreset.summary}</p>
            </div>

            <div className="dashboard-shell__parameters">
              {selectedPreset.parameters.map((spec: ParameterSpec) => (
                <ParameterField
                  key={spec.name}
                  spec={spec}
                  value={parameterValues[spec.name]}
                  error={errors[spec.name]}
                  onChange={handleParamChange}
                />
              ))}
            </div>

            <PresetPreview preview={preview} loading={previewLoading} />

            <div className="dashboard-shell__actions">
              <button
                type="button"
                data-part="btn"
                onClick={handlePreview}
                disabled={previewLoading}
              >
                Preview
              </button>
              <button
                type="button"
                data-part="btn"
                onClick={handleStart}
                disabled={startLoading || !preview?.valid}
              >
                {startLoading ? 'Starting…' : 'Start Run'}
              </button>
            </div>
          </div>
        ) : (
          <div className="dashboard-shell__empty">Select a scenario or run to get started</div>
        )}
      </div>

      <div className="dashboard-shell__statusbar">
        <StatusDot
          status={wsStatus === 'hydrated' ? 'running' : wsStatus === 'connected' ? 'starting' : 'idle'}
        />
        <span>WS: {wsStatus}</span>
      </div>
    </div>
  );
}
