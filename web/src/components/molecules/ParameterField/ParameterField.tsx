import type { ParameterSpec } from '@/types';
import { parameterTypeName } from '@/types';
import './ParameterField.css';

export interface ParameterFieldProps {
  spec: ParameterSpec;
  value: unknown;
  error?: string;
  onChange: (name: string, value: unknown) => void;
}

export function ParameterField({ spec, value, error, onChange }: ParameterFieldProps) {
  const id = `param-${spec.name}`;

  return (
    <div className={['parameter-field', error && 'parameter-field--error'].filter(Boolean).join(' ')}>
      <label className="parameter-field__label" htmlFor={id}>
        {spec.label}
        {spec.required && <span className="parameter-field__required">*</span>}
      </label>
      {spec.help && (
        <span className="parameter-field__description">{spec.help}</span>
      )}
      {renderControl(spec, value, id, onChange)}
      {error && <span className="parameter-field__error">{error}</span>}
    </div>
  );
}

function renderControl(
  spec: ParameterSpec,
  value: unknown,
  id: string,
  onChange: (name: string, value: unknown) => void,
) {
  const type = parameterTypeName(spec.type);
  switch (type) {
    case 'textarea':
      return (
        <textarea
          id={id}
          className="parameter-field__input parameter-field__textarea"
          rows={3}
          value={String(value ?? '')}
          placeholder={spec.placeholder}
          onChange={(e) => onChange(spec.name, e.target.value)}
        />
      );

    case 'number':
      return (
        <input
          id={id}
          type="number"
          className="parameter-field__input"
          value={Number(value ?? 0)}
          min={spec.min}
          max={spec.max}
          placeholder={spec.placeholder}
          onChange={(e) => onChange(spec.name, Number(e.target.value))}
        />
      );

    case 'boolean':
      return (
        <label className="parameter-field__checkbox-label">
          <input
            id={id}
            type="checkbox"
            checked={Boolean(value)}
            onChange={(e) => onChange(spec.name, e.target.checked)}
          />
          <span>{spec.placeholder ?? (spec.required ? 'Required' : 'Optional')}</span>
        </label>
      );

    case 'select':
      return (
        <select
          id={id}
          className="parameter-field__input"
          value={String(value ?? '')}
          onChange={(e) => onChange(spec.name, e.target.value)}
        >
          {spec.options?.map((opt) => (
            <option key={opt.value} value={opt.value}>
              {opt.label}
            </option>
          ))}
        </select>
      );

    // string, date, multiselect fallback to text input
    default:
      return (
        <input
          id={id}
          type={type === 'date' ? 'date' : 'text'}
          className="parameter-field__input"
          value={String(value ?? '')}
          placeholder={spec.placeholder}
          onChange={(e) => onChange(spec.name, e.target.value)}
        />
      );
  }
}
