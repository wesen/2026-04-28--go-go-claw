import './Timestamp.css';

export interface TimestampProps {
  ms: number;
  format?: 'time' | 'datetime' | 'date';
  style?: React.CSSProperties;
}

export function Timestamp({ ms, format = 'time', style }: TimestampProps) {
  if (!ms) return null;
  const date = new Date(ms);
  const str = format === 'date'
    ? date.toLocaleDateString(undefined, { year: 'numeric', month: '2-digit', day: '2-digit' })
    : format === 'datetime'
      ? date.toLocaleString(undefined, { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' })
      : date.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit', second: '2-digit' });
  return <time dateTime={date.toISOString()} className="timestamp" style={style}>{str}</time>;
}
