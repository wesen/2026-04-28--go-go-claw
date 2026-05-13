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
      <div
        style={{
          width: 44, height: '100%', display: 'flex', alignItems: 'flex-start',
          justifyContent: 'center', paddingTop: 8, cursor: 'pointer',
        }}
        onClick={() => setCollapsed(false)}
      >
        <button type="button" title="Open debug pane" style={{ background: 'none', border: 'none', color: '#9ca3af', cursor: 'pointer' }}>▶</button>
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
            <span style={{ color: '#60a5fa' }}>[{ev.ordinal}]</span> {ev.name}
            {ev.payload && <div style={{ color: '#6b7280', marginTop: 2 }}>{ev.payload.slice(0, 200)}</div>}
          </div>
        ))}
      </div>
    </aside>
  );
}
