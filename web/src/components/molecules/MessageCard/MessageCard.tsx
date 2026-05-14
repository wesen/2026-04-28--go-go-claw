import { StreamingCursor, Timestamp } from '../../atoms';
import { MarkdownRenderer } from '../MarkdownRenderer';
import type { ClawMessageEntity } from '@/types';
import './MessageCard.css';

export interface MessageCardProps {
  payload: ClawMessageEntity;
}

export function MessageCard({ payload }: MessageCardProps) {
  const isStreaming = payload.streaming === true;
  const text = payload.text ?? '';

  return (
    <div className="message-card" data-role={payload.role || 'assistant'}>
      <div className="message-card__role">
        <span>{payload.role || 'assistant'}</span>
        {payload.createdAtMs ? <Timestamp ms={payload.createdAtMs} format="datetime" /> : null}
        {isStreaming && <StreamingCursor />}
      </div>
      <div className="message-card__body">
        {text ? (
          <MarkdownRenderer content={text} />
        ) : isStreaming ? (
          <span className="message-card__streaming">...</span>
        ) : null}
      </div>
      {payload.finishReason && (
        <div className="message-card__finish">finish: {payload.finishReason}</div>
      )}
    </div>
  );
}
