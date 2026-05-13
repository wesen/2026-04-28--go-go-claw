import type { PresetSummary } from '@/types';
import './ScenarioCard.css';

export interface ScenarioCardProps {
  preset: PresetSummary;
  selected?: boolean;
  disabled?: boolean;
  onSelect?: (id: string) => void;
}

export function ScenarioCard({ preset, selected = false, disabled = false, onSelect }: ScenarioCardProps) {
  const difficultyLabel = preset.difficulty
    ? preset.difficulty.charAt(0).toUpperCase() + preset.difficulty.slice(1)
    : null;

  return (
    <button
      type="button"
      className={[
        'scenario-card',
        selected && 'scenario-card--selected',
        disabled && 'scenario-card--disabled',
      ]
        .filter(Boolean)
        .join(' ')}
      disabled={disabled}
      onClick={() => onSelect?.(preset.id)}
      data-part="btn"
    >
      <div className="scenario-card__header">
        <span className="scenario-card__title">{preset.title}</span>
        {difficultyLabel && <span className="scenario-card__difficulty">{difficultyLabel}</span>}
      </div>
      <p className="scenario-card__summary">{preset.summary}</p>
      {preset.estimatedRows && (
        <span className="scenario-card__meta">~{preset.estimatedRows} rows</span>
      )}
      {selected && (
        <div className="scenario-card__selected-indicator">▶</div>
      )}
    </button>
  );
}
