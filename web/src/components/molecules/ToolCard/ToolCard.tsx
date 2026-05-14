import { StatusDot } from '../../atoms';
import { CollapsibleCode, Timestamp } from '../../atoms';
import { RunStatusPill } from '../RunStatusPill';
import type { ClawToolExecutionEntity } from '@/types';
import { parseToolArguments, parseToolResult, type ToolResultView } from './toolParsing';
import './ToolCard.css';

export interface ToolCardProps {
  payload: ClawToolExecutionEntity;
}

export function ToolCard({ payload }: ToolCardProps) {
  const duration = payload.durationMs ? `${(payload.durationMs / 1000).toFixed(1)}s` : '';
  const args = parseToolArguments(payload.toolName, payload.input);
  const result = parseToolResult(payload.result);
  const title = payload.toolName || 'unknown';

  return (
    <article className="tool-card" data-status={payload.status || 'idle'}>
      <header className="tool-card__header">
        <div className="tool-card__header-main">
          <div className="tool-card__title-row">
            <StatusDot status={payload.status || 'idle'} size={8} />
            <span className="tool-card__kind">Tool call</span>
            <span className="tool-card__name">{title}</span>
            <RunStatusPill status={payload.status || 'idle'} />
          </div>
          <div className="tool-card__subtitle">{args.summary}</div>
          {payload.toolCallId ? <div className="tool-card__call-id">call_id: {payload.toolCallId}</div> : null}
        </div>
        <div className="tool-card__header-meta">
          {payload.startedAtMs ? <Timestamp ms={payload.startedAtMs} format="datetime" /> : null}
          {payload.finishedAtMs ? <span className="tool-card__range-end">→ <Timestamp ms={payload.finishedAtMs} /></span> : null}
          {duration && <span className="tool-card__duration">{duration}</span>}
        </div>
      </header>

      <div className="tool-card__summary-grid" aria-label="Tool execution summary">
        <SummaryItem label="Arguments" value={payload.input ? 'captured' : 'missing'} />
        <SummaryItem label="Result" value={resultLabel(result)} />
        <SummaryItem label="Lines" value={String(result.lineCount)} />
        <SummaryItem label="Bytes" value={String(result.byteCount)} />
        {result.exitCode !== undefined ? <SummaryItem label="Exit" value={String(result.exitCode)} /> : null}
      </div>

      {args.command ? (
        <section className="tool-card__section tool-card__section--command">
          <div className="tool-card__section-label">Command</div>
          <code className="tool-card__command">{args.command}</code>
          {(args.cwd || args.timeoutMs !== undefined) && (
            <div className="tool-card__command-meta">
              {args.cwd ? <span>cwd: {args.cwd}</span> : null}
              {args.timeoutMs !== undefined ? <span>timeout: {args.timeoutMs}ms</span> : null}
            </div>
          )}
        </section>
      ) : null}

      {payload.input ? (
        <details className="tool-card__details">
          <summary>Arguments JSON</summary>
          <CollapsibleCode code={args.formatted} collapsedLines={12} language="json" />
        </details>
      ) : null}

      <ToolResultSections result={result} running={payload.status === 'running'} />
    </article>
  );
}

function SummaryItem({ label, value }: { label: string; value: string }) {
  return (
    <div className="tool-card__summary-item">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

function ToolResultSections({ result, running }: { result: ToolResultView; running: boolean }) {
  if (result.detectedFormat === 'empty') {
    return <div className="tool-card__empty-result">{running ? 'Waiting for partial result…' : 'No result captured'}</div>;
  }

  return (
    <section className="tool-card__section">
      <div className="tool-card__section-label">{running ? 'Partial result text' : 'Result text'}</div>
      {result.stdout !== undefined || result.stderr !== undefined ? (
        <>
          {result.stdout !== undefined ? <OutputBlock label="stdout" value={result.stdout} /> : null}
          {result.stderr !== undefined ? <OutputBlock label="stderr" value={result.stderr || '(empty)'} /> : null}
        </>
      ) : (
        <CollapsibleCode code={result.text} collapsedLines={14} />
      )}
      {result.formattedRaw !== result.text ? (
        <details className="tool-card__details tool-card__details--raw">
          <summary>Raw result JSON</summary>
          <CollapsibleCode code={result.formattedRaw} collapsedLines={16} language="json" />
        </details>
      ) : null}
    </section>
  );
}

function OutputBlock({ label, value }: { label: string; value: string }) {
  return (
    <div className="tool-card__output-block">
      <div className="tool-card__output-label">{label}</div>
      <CollapsibleCode code={value} collapsedLines={14} />
    </div>
  );
}

function resultLabel(result: ToolResultView): string {
  switch (result.detectedFormat) {
    case 'empty':
      return 'missing';
    case 'mcp-content':
      return 'content text';
    case 'process-result':
      return 'process output';
    case 'json':
      return 'json';
    default:
      return 'text';
  }
}
