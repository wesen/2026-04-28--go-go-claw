import './StatusDot.css';

export type RunStatus = 'idle' | 'starting' | 'running' | 'completed' | 'failed' | 'canceled' | string;

const toneByStatus: Record<string, string> = {
  idle: 'idle',
  starting: 'starting',
  running: 'running',
  completed: 'completed',
  failed: 'failed',
  canceled: 'canceled',
};

export interface StatusDotProps {
  status: RunStatus;
  size?: number;
  label?: string;
}

export function StatusDot({ status, size = 8, label }: StatusDotProps) {
  const tone = toneByStatus[status] ?? 'idle';
  return (
    <span
      className="status-dot"
      data-tone={tone}
      aria-label={label ?? status}
      title={label ?? status}
      style={{ width: size, height: size }}
    />
  );
}
