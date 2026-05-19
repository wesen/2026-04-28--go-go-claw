import { StatusDot, type RunStatus } from '../../atoms';
import './RunStatusPill.css';

export interface RunStatusPillProps {
  status: RunStatus;
}

export function RunStatusPill({ status }: RunStatusPillProps) {
  return (
    <span className="run-status-pill">
      <StatusDot status={status} size={7} />
      {status}
    </span>
  );
}
