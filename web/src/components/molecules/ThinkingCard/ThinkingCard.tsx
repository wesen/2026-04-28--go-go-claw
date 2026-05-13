import { useState } from 'react';
import { StreamingCursor } from '../../atoms';
import type { ClawThinkingEntity } from '@/types';
import './ThinkingCard.css';

export interface ThinkingCardProps {
  payload: ClawThinkingEntity;
  defaultCollapsed?: boolean;
}

export function ThinkingCard({ payload, defaultCollapsed = true }: ThinkingCardProps) {
  const [collapsed, setCollapsed] = useState(defaultCollapsed);
  const isStreaming = payload.streaming === true;
  const text = payload.text ?? '';

  return (
    <div className="thinking-card" data-collapsed={collapsed || undefined}>
      <div className="thinking-card__header" onClick={() => setCollapsed((c) => !c)} aria-expanded={!collapsed}>
        <span className="thinking-card__arrow">{collapsed ? '▶' : '▼'}</span>
        <span>Thinking</span>
        {isStreaming && <StreamingCursor />}
      </div>
      {!collapsed && (
        <div className="thinking-card__body">
          {text || (isStreaming ? '...' : '')}
        </div>
      )}
    </div>
  );
}
