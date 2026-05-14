export type ToolArgumentsView = {
  raw: string;
  parsed?: unknown;
  command?: string;
  cwd?: string;
  timeoutMs?: number;
  summary: string;
  formatted: string;
};

export type ToolResultBlock = {
  type: string;
  text?: string;
  json?: unknown;
};

export type ToolResultView = {
  raw: string;
  parsed?: unknown;
  text: string;
  stdout?: string;
  stderr?: string;
  exitCode?: number;
  blocks: ToolResultBlock[];
  formattedRaw: string;
  lineCount: number;
  byteCount: number;
  detectedFormat: 'empty' | 'plain-text' | 'json' | 'mcp-content' | 'process-result';
};

export function parseToolArguments(toolName: string, raw: string | undefined | null): ToolArgumentsView {
  const value = raw ?? '';
  const parsed = tryParseJSON(value);
  if (!parsed.ok) {
    const summary = firstLine(value) || 'No arguments captured';
    return { raw: value, summary, formatted: value };
  }

  const object = isRecord(parsed.value) ? parsed.value : undefined;
  const command = object && typeof object.command === 'string' ? object.command : undefined;
  const cwd = object && typeof object.cwd === 'string' ? object.cwd : undefined;
  const timeoutMs = object ? numberField(object, ['timeout_ms', 'timeoutMs', 'timeout']) : undefined;
  const formatted = JSON.stringify(parsed.value, null, 2);

  if ((toolName === 'bash' || command) && command) {
    return { raw: value, parsed: parsed.value, command, cwd, timeoutMs, summary: command, formatted };
  }

  return {
    raw: value,
    parsed: parsed.value,
    summary: summarizeParsedArguments(parsed.value),
    formatted,
  };
}

export function parseToolResult(raw: string | undefined | null): ToolResultView {
  const value = raw ?? '';
  if (!value.trim()) {
    return emptyResult(value);
  }

  const parsed = tryParseJSON(value);
  if (!parsed.ok) {
    return plainTextResult(value);
  }

  if (isRecord(parsed.value)) {
    const content = parsed.value.content;
    if (Array.isArray(content)) {
      const blocks = content.map((block) => parseContentBlock(block));
      const text = blocks
        .filter((block) => typeof block.text === 'string')
        .map((block) => block.text)
        .join('\n');
      return {
        raw: value,
        parsed: parsed.value,
        text: text || JSON.stringify(parsed.value, null, 2),
        blocks,
        formattedRaw: JSON.stringify(parsed.value, null, 2),
        lineCount: countLines(text || value),
        byteCount: countBytes(value),
        detectedFormat: 'mcp-content',
      };
    }

    const stdout = stringField(parsed.value, ['stdout', 'out']);
    const stderr = stringField(parsed.value, ['stderr', 'err']);
    const exitCode = numberField(parsed.value, ['exit_code', 'exitCode', 'code']);
    if (stdout !== undefined || stderr !== undefined || exitCode !== undefined) {
      const text = stdout || stderr || JSON.stringify(parsed.value, null, 2);
      return {
        raw: value,
        parsed: parsed.value,
        text,
        stdout,
        stderr,
        exitCode,
        blocks: [],
        formattedRaw: JSON.stringify(parsed.value, null, 2),
        lineCount: countLines(text),
        byteCount: countBytes(value),
        detectedFormat: 'process-result',
      };
    }
  }

  const formatted = JSON.stringify(parsed.value, null, 2);
  return {
    raw: value,
    parsed: parsed.value,
    text: formatted,
    blocks: [],
    formattedRaw: formatted,
    lineCount: countLines(formatted),
    byteCount: countBytes(value),
    detectedFormat: 'json',
  };
}

function emptyResult(raw: string): ToolResultView {
  return {
    raw,
    text: '',
    blocks: [],
    formattedRaw: raw,
    lineCount: 0,
    byteCount: countBytes(raw),
    detectedFormat: 'empty',
  };
}

function plainTextResult(raw: string): ToolResultView {
  return {
    raw,
    text: raw,
    blocks: [],
    formattedRaw: raw,
    lineCount: countLines(raw),
    byteCount: countBytes(raw),
    detectedFormat: 'plain-text',
  };
}

function parseContentBlock(block: unknown): ToolResultBlock {
  if (!isRecord(block)) return { type: 'unknown', json: block };
  const type = typeof block.type === 'string' ? block.type : 'unknown';
  if (typeof block.text === 'string') return { type, text: block.text };
  return { type, json: block };
}

function tryParseJSON(raw: string): { ok: true; value: unknown } | { ok: false } {
  try {
    return { ok: true, value: JSON.parse(raw) };
  } catch {
    return { ok: false };
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function stringField(record: Record<string, unknown>, keys: string[]): string | undefined {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'string') return value;
  }
  return undefined;
}

function numberField(record: Record<string, unknown>, keys: string[]): number | undefined {
  for (const key of keys) {
    const value = record[key];
    if (typeof value === 'number' && Number.isFinite(value)) return value;
    if (typeof value === 'string' && value.trim() !== '') {
      const parsed = Number(value);
      if (Number.isFinite(parsed)) return parsed;
    }
  }
  return undefined;
}

function summarizeParsedArguments(value: unknown): string {
  if (Array.isArray(value)) return `${value.length} array item${value.length === 1 ? '' : 's'}`;
  if (isRecord(value)) {
    const keys = Object.keys(value);
    if (keys.length === 0) return 'Empty argument object';
    return keys.slice(0, 4).join(', ') + (keys.length > 4 ? `, +${keys.length - 4}` : '');
  }
  return String(value);
}

function firstLine(value: string): string {
  return value.split('\n')[0]?.trim() ?? '';
}

function countLines(value: string): number {
  if (!value) return 0;
  return value.split('\n').length;
}

function countBytes(value: string): number {
  return new TextEncoder().encode(value).length;
}
