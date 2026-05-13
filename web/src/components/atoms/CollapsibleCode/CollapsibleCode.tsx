import { useState } from 'react';
import './CollapsibleCode.css';

export interface CollapsibleCodeProps {
  code: string;
  collapsedLines?: number;
  language?: string;
}

export function CollapsibleCode({ code, collapsedLines = 8, language }: CollapsibleCodeProps) {
  const [expanded, setExpanded] = useState(false);
  const lineCount = code.split('\n').length;
  const needsCollapse = lineCount > collapsedLines;

  return (
    <div className="collapsible-code" data-expanded={expanded || undefined}>
      <pre>
        <code>{code}</code>
      </pre>
      {needsCollapse && (
        <button className="collapsible-code__toggle" type="button" onClick={() => setExpanded((e) => !e)}>
          {expanded ? 'Show less' : `Show all (${lineCount} lines)`}
        </button>
      )}
    </div>
  );
}
