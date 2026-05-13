import type { AppDispatch } from '@/store/store';
import { dashboardSlice } from '@/store/dashboardSlice';
import type { ServerFrame, SnapshotFrame, UIEventFrame } from '@/types';
import { reduceUIEvent } from './reduceUIEvent';

const DASHBOARD_SESSION_ID = 'dashboard';

/**
 * DashboardWsManager manages a single WebSocket connection that can
 * subscribe to multiple sessions: the aggregate "dashboard" session
 * for run list updates, and per-run sessions for detailed timeline.
 */
export class DashboardWsManager {
  private ws: WebSocket | null = null;
  private nonce = 0;
  private hydrated = false;
  private pendingFrames: UIEventFrame[] = [];
  private pingInterval: ReturnType<typeof setInterval> | null = null;

  connect(url: string, dispatch: AppDispatch): void {
    this.disconnect();
    this.nonce++;
    const currentNonce = this.nonce;

    dispatch(dashboardSlice.actions.setWsStatus('connecting'));
    const ws = new WebSocket(url);
    this.ws = ws;

    ws.onopen = () => {
      if (currentNonce !== this.nonce) return;
      dispatch(dashboardSlice.actions.setWsStatus('connected'));

      // Subscribe to the aggregate dashboard session on connect
      this.send({ type: 'subscribe', sessionId: DASHBOARD_SESSION_ID, sinceOrdinal: '0' });

      // Start ping interval
      this.pingInterval = setInterval(() => {
        this.send({ type: 'ping' });
      }, 30_000);
    };

    ws.onclose = () => {
      if (currentNonce !== this.nonce) return;
      dispatch(dashboardSlice.actions.setWsStatus('closed'));
      this.cleanup();
    };

    ws.onerror = () => {
      if (currentNonce !== this.nonce) return;
      dispatch(dashboardSlice.actions.setWsStatus('error'));
    };

    ws.onmessage = (event) => {
      if (currentNonce !== this.nonce) return;
      try {
        const frame: ServerFrame = JSON.parse(String(event.data));
        this.handleFrame(frame, dispatch);
      } catch {
        // Ignore malformed frames
      }
    };
  }

  disconnect(): void {
    this.nonce++;
    this.cleanup();
    try {
      this.ws?.close();
    } catch {
      // Already closed
    }
    this.ws = null;
    this.hydrated = false;
    this.pendingFrames = [];
  }

  subscribe(sessionId: string, sinceOrdinal = 0): void {
    this.send({ type: 'subscribe', sessionId, sinceOrdinal: String(sinceOrdinal) });
  }

  unsubscribe(sessionId: string): void {
    this.send({ type: 'unsubscribe', sessionId });
  }

  selectRun(runId: string | null, dispatch: AppDispatch): void {
    // Unsubscribe from previous run session if any
    const prev = (window as any).__clawSelectedRunId as string | undefined;
    if (prev && prev !== runId) {
      this.unsubscribe(prev);
    }
    (window as any).__clawSelectedRunId = runId ?? undefined;

    dispatch(dashboardSlice.actions.selectRun(runId));

    if (runId) {
      this.subscribe(runId, 0);
    }
  }

  get status(): string {
    return this.ws?.readyState === WebSocket.OPEN ? 'connected' : 'disconnected';
  }

  private handleFrame(frame: ServerFrame, dispatch: AppDispatch): void {
    const type = (frame as any).type as string;

    if (type === 'hello') {
      const connectionId = (frame as any).connectionId as string;
      dispatch(dashboardSlice.actions.setConnectionId(connectionId));
      return;
    }

    if (type === 'snapshot') {
      const sf = frame as SnapshotFrame;
      const ordinal = safeOrdinal(sf.ordinal);
      const entities = sf.entities ?? [];

      dispatch(dashboardSlice.actions.applySnapshot({ entities, ordinal }));
      this.hydrated = true;

      // Flush buffered UI events that arrived before the snapshot
      const buffered = this.pendingFrames;
      this.pendingFrames = [];
      for (const next of buffered) {
        this.applyUIEvent(next, dispatch);
      }

      dispatch(dashboardSlice.actions.setWsStatus('hydrated'));
      return;
    }

    if (type === 'subscribed') {
      // No action needed
      return;
    }

    if (type === 'ui-event') {
      if (!this.hydrated) {
        this.pendingFrames.push(frame as UIEventFrame);
        return;
      }
      this.applyUIEvent(frame as UIEventFrame, dispatch);
      return;
    }

    if (type === 'error') {
      console.warn('Dashboard WS error:', (frame as any).error);
      return;
    }

    if (type === 'pong') {
      return;
    }
  }

  private applyUIEvent(frame: UIEventFrame, dispatch: AppDispatch): void {
    // Record debug event
    dispatch(dashboardSlice.actions.pushDebugEvent({
      name: frame.name,
      ordinal: safeOrdinal(frame.ordinal),
      payload: JSON.stringify(frame.payload).slice(0, 200),
    }));

    const entities = reduceUIEvent(frame);
    for (const entity of entities) {
      if (entity.id) {
        dispatch(dashboardSlice.actions.upsertEntityAction(entity));
      }
    }

    const ordinal = safeOrdinal(frame.ordinal);
    if (ordinal > 0) {
      dispatch(dashboardSlice.actions.setLastOrdinal(ordinal));
    }
  }

  private send(frame: Record<string, unknown>): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(frame));
    }
  }

  private cleanup(): void {
    if (this.pingInterval) {
      clearInterval(this.pingInterval);
      this.pingInterval = null;
    }
  }
}

function safeOrdinal(raw: unknown): number {
  if (typeof raw === 'number' && Number.isFinite(raw)) return raw;
  if (typeof raw === 'string' && raw.trim()) {
    const n = Number(raw);
    if (Number.isFinite(n)) return n;
  }
  return 0;
}

export function buildDashboardWsUrl(basePrefix?: string): string {
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
  const prefix = basePrefix ?? '';
  return `${proto}://${window.location.host}${prefix}/api/dashboard/ws`;
}

export const wsManager = new DashboardWsManager();
