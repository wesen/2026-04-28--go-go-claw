import { useState } from 'react';
import './DebugPane.css';

export interface DebugPaneProps {
  events: { name: string; ordinal: number; payload: string }[];
  collapsed?: boolean;
  onClear?: () => void;
}

export function DebugPane({ events, collapsed: defaultCollapsed = false, onClear }: DebugPaneProps) {
  const [collapsed, setCollapsed] = useState(defaultCollapsed);

  if (collapsed) {
    return (
      <div className="debug-pane__collapsed" onClick={() => setCollapsed(false)}>
        <button type="button" title="Open debug pane" className="debug-pane__open-btn">▶</button>
      </div>
    );
  }

  return (
    <aside className="debug-pane">
      <div className="debug-pane__header">
        <span>Debug</span>
        <button className="debug-pane__toggle" type="button" onClick={() => setCollapsed(true)}>✕</button>
        {onClear && <button className="debug-pane__toggle" type="button" onClick={onClear}>Clear</button>}
      </div>
      <div className="debug-pane__events">
        {events.map((ev, i) => (
          <div key={i} className="debug-pane__event">
            <span className="debug-pane__ordinal">[{ev.ordinal}]</span> {ev.name}
            {ev.payload && <div className="debug-pane__payload">{ev.payload.slice(0, 200)}</div>}
          </div>
        ))}
      </div>
    </aside>
  );
}
