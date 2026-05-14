import { CollapsibleCode, Timestamp } from '../../atoms';
import type { ClawRawFrameEntity } from '@/types';
import './RawFrameCard.css';

export interface RawFrameCardProps {
  payload: ClawRawFrameEntity;
}

export function RawFrameCard({ payload }: RawFrameCardProps) {
  return (
    <div className="raw-frame-card">
      <div className="raw-frame-card__header">
        <span className="raw-frame-card__type">{payload.frameType || 'unknown'}</span>
        {payload.observedAtMs ? <Timestamp ms={payload.observedAtMs} format="datetime" /> : null}
      </div>
      {payload.rawJson && <CollapsibleCode code={formatRaw(payload.rawJson)} />}
    </div>
  );
}

function formatRaw(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}
