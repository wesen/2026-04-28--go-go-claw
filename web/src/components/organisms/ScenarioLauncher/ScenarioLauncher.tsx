import { useState, useCallback, useMemo } from 'react';
import type { PresetSummary, PresetPreviewResponse, ParameterSpec } from '@/types';
import { buildInitialValues } from '@/types';
import { ScenarioCard } from '../../molecules/ScenarioCard';
import { ParameterField } from '../../molecules/ParameterField';
import { PresetPreview } from '../PresetPreview';
import './ScenarioLauncher.css';

export interface ScenarioLauncherProps {
  presets: PresetSummary[];
  loading?: boolean;
  onPreview?: (presetId: string, parameters: Record<string, unknown>) => Promise<PresetPreviewResponse | null>;
  onStartRun?: (presetId: string, parameters: Record<string, unknown>) => Promise<void>;
  /** Show advanced raw DB path inputs */
  showAdvanced?: boolean;
}

export function ScenarioLauncher({
  presets,
  loading = false,
  onPreview,
  onStartRun,
  showAdvanced: showAdvancedProp = false,
}: ScenarioLauncherProps) {
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [parameterValues, setParameterValues] = useState<Record<string, unknown>>({});
  const [preview, setPreview] = useState<PresetPreviewResponse | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [startLoading, setStartLoading] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [showAdvanced, setShowAdvanced] = useState(showAdvancedProp);
  const [inputDbPath, setInputDbPath] = useState('');
  const [outputDbPath, setOutputDbPath] = useState('');

  const selectedPreset = useMemo(
    () => presets.find((p) => p.id === selectedId) ?? null,
    [presets, selectedId],
  );

  const handleSelect = useCallback(
    (id: string) => {
      if (id === selectedId) return;
      setSelectedId(id);
      setPreview(null);
      setErrors({});
      const preset = presets.find((p) => p.id === id);
      if (preset) {
        setParameterValues(buildInitialValues(preset.parameters));
      }
    },
    [presets, selectedId],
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
    if (!selectedId || !onPreview) return;
    // Basic validation
    const preset = presets.find((p) => p.id === selectedId);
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
    setErrors({});
    try {
      const result = await onPreview(selectedId, parameterValues);
      setPreview(result);
    } finally {
      setPreviewLoading(false);
    }
  }, [selectedId, parameterValues, presets, onPreview]);

  const handleStart = useCallback(async () => {
    if (!selectedId || !onStartRun) return;
    setStartLoading(true);
    try {
      await onStartRun(selectedId, parameterValues);
    } finally {
      setStartLoading(false);
    }
  }, [selectedId, parameterValues, onStartRun]);

  // Group presets by category
  const categories = useMemo(() => {
    const map = new Map<string, PresetSummary[]>();
    for (const p of presets) {
      const existing = map.get(p.category) ?? [];
      existing.push(p);
      map.set(p.category, existing);
    }
    return Array.from(map.entries());
  }, [presets]);

  if (loading) {
    return (
      <div className="scenario-launcher scenario-launcher--loading">
        <span>Loading scenarios…</span>
      </div>
    );
  }

  return (
    <div className="scenario-launcher">
      {/* Left: scenario catalog */}
      <div className="scenario-launcher__catalog">
        {categories.map(([category, items]) => (
          <div key={category} className="scenario-launcher__category">
            <h4 className="scenario-launcher__category-heading">
              {category.charAt(0).toUpperCase() + category.slice(1)}
            </h4>
            {items.map((preset) => (
              <ScenarioCard
                key={preset.id}
                preset={preset}
                selected={preset.id === selectedId}
                onSelect={handleSelect}
              />
            ))}
          </div>
        ))}
      </div>

      {/* Right: form + preview */}
      <div className="scenario-launcher__form-area">
        {selectedPreset ? (
          <>
            <div className="scenario-launcher__preset-header">
              <h3 className="scenario-launcher__preset-title">{selectedPreset.title}</h3>
              <p className="scenario-launcher__preset-summary">{selectedPreset.summary}</p>
            </div>

            <div className="scenario-launcher__parameters">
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

            <div className="scenario-launcher__actions">
              <button
                type="button"
                data-part="btn"
                className="scenario-launcher__advanced-toggle"
                onClick={() => setShowAdvanced((v) => !v)}
              >
                Advanced paths {showAdvanced ? '▾' : '▸'}
              </button>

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

            {showAdvanced && (
              <div className="scenario-launcher__advanced">
                <div className="scenario-launcher__advanced-field">
                  <label className="scenario-launcher__advanced-label">Input DB path</label>
                  <input
                    className="scenario-launcher__advanced-input"
                    value={inputDbPath}
                    onChange={(e) => setInputDbPath(e.target.value)}
                    placeholder="(auto-generated)"
                  />
                </div>
                <div className="scenario-launcher__advanced-field">
                  <label className="scenario-launcher__advanced-label">Output DB path</label>
                  <input
                    className="scenario-launcher__advanced-input"
                    value={outputDbPath}
                    onChange={(e) => setOutputDbPath(e.target.value)}
                    placeholder="(auto-generated)"
                  />
                </div>
              </div>
            )}
          </>
        ) : (
          <div className="scenario-launcher__empty">
            Select a scenario to configure and start a run.
          </div>
        )}
      </div>
    </div>
  );
}
