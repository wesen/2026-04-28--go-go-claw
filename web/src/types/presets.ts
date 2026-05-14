// Preset/scenario API types are generated from proto/claw/presets/v1/presets.proto.
// Keep only UI-specific helpers in this file.

import {
  ParameterType,
  type FieldError,
  type MaterializeSummary,
  type ParameterOption,
  type ParameterSpec,
  type Preset,
  type PresetApiError,
  type PresetDetailResponse,
  type PresetListResponse,
  type PresetSummary,
  type PreviewRequest,
  type PreviewResult,
  type SchemaSummary,
  type StartPresetRunRequest,
  type StartPresetRunResponse,
  type TableSummary,
} from '@/pb/proto/claw/presets/v1/presets_pb';

export { ParameterType };
export type {
  FieldError,
  MaterializeSummary,
  ParameterOption,
  ParameterSpec,
  Preset,
  PresetApiError,
  PresetDetailResponse,
  PresetListResponse,
  PresetSummary,
  PreviewRequest,
  PreviewResult,
  SchemaSummary,
  StartPresetRunRequest,
  StartPresetRunResponse,
  TableSummary,
};

// Backwards-compatible UI aliases while components are migrated.
export type ListPresetsResponse = PresetListResponse;
export type PresetPreviewRequest = PreviewRequest;
export type PresetPreviewResponse = PreviewResult;
export type PresetStartRequest = StartPresetRunRequest;
export type PresetStartResponse = StartPresetRunResponse;
export type PresetRunInfo = MaterializeSummary;
export type InputSummary = SchemaSummary;
export type OutputSummary = SchemaSummary;

/** Build initial form values from generated parameter specs using their defaults. */
export function buildInitialValues(params: ParameterSpec[]): Record<string, unknown> {
  const values: Record<string, unknown> = {};
  for (const p of params) {
    values[p.name] = plainDefaultValue(p.defaultValue) ?? defaultValueForType(p.type);
  }
  return values;
}

export function parameterTypeName(type: ParameterType): string {
  switch (type) {
    case ParameterType.STRING:
      return 'string';
    case ParameterType.TEXTAREA:
      return 'textarea';
    case ParameterType.NUMBER:
      return 'number';
    case ParameterType.BOOLEAN:
      return 'boolean';
    case ParameterType.SELECT:
      return 'select';
    case ParameterType.MULTI_SELECT:
      return 'multiselect';
    case ParameterType.DATE:
      return 'date';
    default:
      return 'string';
  }
}

export function difficultyLabel(difficulty: number): string | null {
  switch (difficulty) {
    case 1:
      return 'Easy';
    case 2:
      return 'Medium';
    case 3:
      return 'Hard';
    default:
      return null;
  }
}

function plainDefaultValue(value: unknown): unknown {
  if (!value || typeof value !== 'object') {
    return value;
  }
  const maybeValue = value as { kind?: { case?: string; value?: unknown } };
  switch (maybeValue.kind?.case) {
    case 'nullValue':
      return null;
    case 'numberValue':
    case 'stringValue':
    case 'boolValue':
    case 'structValue':
    case 'listValue':
      return maybeValue.kind.value;
    default:
      return value;
  }
}

function defaultValueForType(type: ParameterType): unknown {
  switch (type) {
    case ParameterType.BOOLEAN:
      return false;
    case ParameterType.NUMBER:
      return 0;
    case ParameterType.MULTI_SELECT:
      return [];
    default:
      return '';
  }
}
