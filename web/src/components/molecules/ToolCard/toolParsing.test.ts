import { describe, expect, it } from 'vitest';
import { parseToolArguments, parseToolResult } from './toolParsing';

describe('parseToolArguments', () => {
  it('extracts bash command summaries', () => {
    const view = parseToolArguments('bash', JSON.stringify({ command: 'sqlite3 /data/input.db ".schema"', cwd: '/work', timeout_ms: 1000 }));
    expect(view.command).toBe('sqlite3 /data/input.db ".schema"');
    expect(view.cwd).toBe('/work');
    expect(view.timeoutMs).toBe(1000);
    expect(view.summary).toBe('sqlite3 /data/input.db ".schema"');
  });

  it('keeps invalid JSON as plain text', () => {
    const view = parseToolArguments('custom', 'not json\nsecond line');
    expect(view.parsed).toBeUndefined();
    expect(view.summary).toBe('not json');
    expect(view.formatted).toBe('not json\nsecond line');
  });
});

describe('parseToolResult', () => {
  it('extracts text from MCP content arrays', () => {
    const view = parseToolResult('{"content":[{"type":"text","text":"hello"},{"type":"text","text":"world"}]}');
    expect(view.detectedFormat).toBe('mcp-content');
    expect(view.text).toBe('hello\nworld');
    expect(view.blocks).toHaveLength(2);
  });

  it('splits stdout stderr and exit code process results', () => {
    const view = parseToolResult('{"stdout":"ok","stderr":"warn","exit_code":2}');
    expect(view.detectedFormat).toBe('process-result');
    expect(view.stdout).toBe('ok');
    expect(view.stderr).toBe('warn');
    expect(view.exitCode).toBe(2);
  });

  it('keeps plain text results as plain text', () => {
    const view = parseToolResult('line 1\nline 2');
    expect(view.detectedFormat).toBe('plain-text');
    expect(view.lineCount).toBe(2);
    expect(view.text).toBe('line 1\nline 2');
  });
});
