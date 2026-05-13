export interface TimestampProps {
  ms: number;
  style?: React.CSSProperties;
}

export function Timestamp({ ms, style }: TimestampProps) {
  if (!ms) return null;
  const date = new Date(ms);
  const str = date.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  return <time dateTime={date.toISOString()} style={{ fontSize: 11, color: '#6b7280', ...style }}>{str}</time>;
}
