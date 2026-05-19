import { useState } from 'react';
import { StreamingCursor, Timestamp } from '../../atoms';
import { MarkdownRenderer } from '../MarkdownRenderer';
import type { ClawThinkingEntity } from '@/types';
import './ThinkingCard.css';

export interface ThinkingCardProps {
  payload: ClawThinkingEntity;
  defaultCollapsed?: boolean;
}

export function ThinkingCard({ payload, defaultCollapsed = false }: ThinkingCardProps) {
  const [collapsed, setCollapsed] = useState(defaultCollapsed);
  const isStreaming = payload.streaming === true;
  const text = payload.text ?? '';

  return (
    <div className="thinking-card" data-collapsed={collapsed || undefined}>
      <div className="thinking-card__header" onClick={() => setCollapsed((c) => !c)} aria-expanded={!collapsed}>
        <span className="thinking-card__arrow">{collapsed ? '▶' : '▼'}</span>
        <span>Thinking</span>
        {payload.createdAtMs ? <Timestamp ms={payload.createdAtMs} format="datetime" /> : null}
        {isStreaming && <StreamingCursor />}
      </div>
      {!collapsed && (
        <div className="thinking-card__body">
          {text ? <MarkdownRenderer content={text} /> : isStreaming ? '...' : null}
        </div>
      )}
    </div>
  );
}
