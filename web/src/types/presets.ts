// Preset/scenario types for the Agent Dashboard Preset Launcher UI
// Matches the backend contract described in the graphic designer getting started guide.

// ─── Parameter spec (from backend) ──────────────────────────────────────────

export type ParameterType = 'string' | 'textarea' | 'number' | 'boolean' | 'select' | 'multiselect' | 'date';

export interface ParameterOption {
  value: string;
  label: string;
}

export interface ParameterSpec {
  name: string;
  label: string;
  type: ParameterType;
  required?: boolean;
  default?: unknown;
  description?: string;
  options?: ParameterOption[];         // for select/multiselect
  placeholder?: string;
  min?: number;
  max?: number;
}

// ─── Preset summary (list item) ─────────────────────────────────────────────

export interface PresetSummary {
  id: string;
  version: string;
  title: string;
  summary: string;
  category: string;
  difficulty?: 'easy' | 'medium' | 'hard';
  estimatedRows?: number;
  parameters: ParameterSpec[];
  outputTables: string[];
  tags?: string[];
}

// ─── API response shapes ────────────────────────────────────────────────────

export interface ListPresetsResponse {
  presets: PresetSummary[];
}

export interface PresetPreviewRequest {
  parameters: Record<string, unknown>;
}

export interface TableSummary {
  name: string;
  rows: number;
}

export interface InputSummary {
  tables: TableSummary[];
}

export interface OutputSummary {
  tables: string[];
}

export interface PresetPreviewResponse {
  presetId: string;
  valid: boolean;
  warnings: string[];
  renderedPrompt: string;
  inputSummary: InputSummary;
  outputSummary: OutputSummary;
}

export interface PresetStartRequest {
  parameters: Record<string, unknown>;
}

export interface PresetRunInfo {
  id: string;
  version: string;
  inputDbPath: string;
  outputDbPath: string;
}

export interface PresetStartResponse {
  sessionId: string;
  runId: string;
  accepted: boolean;
  status: string;
  preset: PresetRunInfo;
}

// ─── Form state helpers ─────────────────────────────────────────────────────

/** Build initial form values from parameter specs using their defaults. */
export function buildInitialValues(params: ParameterSpec[]): Record<string, unknown> {
  const values: Record<string, unknown> = {};
  for (const p of params) {
    values[p.name] = p.default ?? (p.type === 'boolean' ? false : p.type === 'number' ? 0 : '');
  }
  return values;
}
