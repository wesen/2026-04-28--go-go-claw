import type { PresetPreviewResponse } from '@/types';
import './PresetPreview.css';

export interface PresetPreviewProps {
  preview: PresetPreviewResponse | null;
  loading?: boolean;
}

export function PresetPreview({ preview, loading = false }: PresetPreviewProps) {
  if (loading) {
    return (
      <div className="preset-preview preset-preview--loading">
        <span className="preset-preview__loading-text">Generating preview…</span>
      </div>
    );
  }

  if (!preview) {
    return null;
  }

  return (
    <div className="preset-preview">
      <h4 className="preset-preview__heading">Preview</h4>

      {!preview.valid && (
        <div className="preset-preview__invalid">
          <span>⚠ Invalid parameters</span>
          {preview.fieldErrors.length > 0 && (
            <ul className="preset-preview__field-errors">
              {preview.fieldErrors.map((fe, i) => (
                <li key={i}>{fe.field}: {fe.message}</li>
              ))}
            </ul>
          )}
        </div>
      )}

      {preview.warnings.length > 0 && (
        <div className="preset-preview__warnings">
          {preview.warnings.map((w, i) => (
            <div key={i} className="preset-preview__warning">⚠ {w}</div>
          ))}
        </div>
      )}

      {preview.valid && (
        <>
          <div className="preset-preview__section">
            <span className="preset-preview__section-label">Input</span>
            <span className="preset-preview__section-value">
              {preview.inputSummary?.tables.map((t) => `${t.name} (${t.rows})`).join(', ')}
            </span>
          </div>

          <div className="preset-preview__section">
            <span className="preset-preview__section-label">Output</span>
            <span className="preset-preview__section-value">
              {preview.outputSummary?.tables.map((t) => t.name).join(', ')}
            </span>
          </div>

          <div className="preset-preview__section">
            <span className="preset-preview__section-label">Prompt</span>
            <span className="preset-preview__section-value">
              {preview.renderedPrompt.length.toLocaleString()} chars
            </span>
          </div>

          {preview.renderedPrompt && (
            <details className="preset-preview__prompt-details">
              <summary className="preset-preview__prompt-toggle">Show full prompt</summary>
              <pre className="preset-preview__prompt-text">{preview.renderedPrompt}</pre>
            </details>
          )}
        </>
      )}
    </div>
  );
}
