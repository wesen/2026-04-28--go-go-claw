import './StreamingCursor.css';

export interface StreamingCursorProps {
  /** Whether to show the cursor. When false, renders nothing. */
  active?: boolean;
}

export function StreamingCursor({ active = true }: StreamingCursorProps) {
  if (!active) return null;
  return <span className="streaming-cursor" aria-label="streaming" />;
}
