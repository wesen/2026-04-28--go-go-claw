import type { AppDispatch } from '@/store/store';
import { dashboardSlice } from '@/store/dashboardSlice';
import type { ServerFrame, UiEventFrame } from '@/pb/external/sessionstream/transport_pb';
import { debugFrameFromServerFrame, debugFrameFromUIEvent } from './debugFrames';
import { decodeServerFrame, encodePingFrame, encodeSubscribeFrame, encodeUnsubscribeFrame, numberFromBigInt } from './protobuf';
import { parseSnapshotEntities } from './snapshotMapping';
import { parseUIEventEntities } from './uiEventMapping';
import { recordLifecycle, recordParsedFrame, recordRawWS, recordSnapshotDebug, recordUIEventDebug } from './streamDebug';

const DASHBOARD_SESSION_ID = 'dashboard';

/**
 * DashboardWsManager manages a single sessionstream WebSocket connection that
 * subscribes to the aggregate dashboard session and, when selected, one run
 * session. The wire contract is protobuf JSON:
 *
 *   ClientFrame/ServerFrame from sessionstream.v1.transport.proto
 *     + google.protobuf.Any payloads containing claw.dashboard.v1 messages.
 */
export class DashboardWsManager {
  private ws: WebSocket | null = null;
  private nonce = 0;
  private hydratedSessions = new Set<string>();
  private pendingBySession = new Map<string, UiEventFrame[]>();
  private pingInterval: ReturnType<typeof setInterval> | null = null;
  private selectedRunId: string | null = null;

  connect(url: string, dispatch: AppDispatch): void {
    this.disconnect();
    this.nonce++;
    const currentNonce = this.nonce;

    dispatch(dashboardSlice.actions.setWsStatus('connecting'));
    recordLifecycle(this.selectedRunId || DASHBOARD_SESSION_ID, 'connect-start', { url });
    const ws = new WebSocket(url);
    this.ws = ws;

    ws.onopen = () => {
      if (currentNonce !== this.nonce) return;
      dispatch(dashboardSlice.actions.setWsStatus('connected'));
      recordLifecycle(this.selectedRunId || DASHBOARD_SESSION_ID, 'open');

      this.pingInterval = setInterval(() => {
        this.sendEncoded(encodePingFrame(String(Date.now())));
      }, 30_000);
    };

    ws.onclose = (event) => {
      if (currentNonce !== this.nonce) return;
      recordLifecycle(this.selectedRunId || DASHBOARD_SESSION_ID, 'close', { code: event.code, reason: event.reason });
      dispatch(dashboardSlice.actions.setWsStatus('closed'));
      this.cleanup();
    };

    ws.onerror = () => {
      if (currentNonce !== this.nonce) return;
      recordLifecycle(this.selectedRunId || DASHBOARD_SESSION_ID, 'error');
      dispatch(dashboardSlice.actions.setWsStatus('error'));
    };

    ws.onmessage = (event) => {
      if (currentNonce !== this.nonce) return;
      try {
        const raw = String(event.data);
        recordRawWS(this.selectedRunId || DASHBOARD_SESSION_ID, raw);
        const parsed = JSON.parse(raw);
        const frame = decodeServerFrame(parsed);
        this.handleFrame(frame, dispatch);
      } catch (err) {
        dispatch(dashboardSlice.actions.pushDebugEvent({
          name: 'ws-decode-error',
          ordinal: 0,
          payload: String(err).slice(0, 200),
        }));
        dispatch(dashboardSlice.actions.setWsStatus('error'));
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
    this.hydratedSessions.clear();
    this.pendingBySession.clear();
  }

  subscribe(sessionId: string, sinceOrdinal = 0): void {
    this.sendEncoded(encodeSubscribeFrame(sessionId, sinceOrdinal));
  }

  unsubscribe(sessionId: string): void {
    this.hydratedSessions.delete(sessionId);
    this.pendingBySession.delete(sessionId);
    this.sendEncoded(encodeUnsubscribeFrame(sessionId));
  }

  selectRun(runId: string | null, dispatch: AppDispatch): void {
    if (this.selectedRunId && this.selectedRunId !== runId) {
      this.unsubscribe(this.selectedRunId);
    }
    this.selectedRunId = runId;

    dispatch(dashboardSlice.actions.selectRun(runId));

    if (runId) {
      this.subscribe(runId, 0);
    }
  }

  get status(): string {
    return this.ws?.readyState === WebSocket.OPEN ? 'connected' : 'disconnected';
  }

  private handleFrame(frame: ServerFrame, dispatch: AppDispatch): void {
    const debugFrame = debugFrameFromServerFrame(frame);
    if (debugFrame) {
      dispatch(dashboardSlice.actions.pushDebugEvent(debugFrame));
      recordParsedFrame(this.selectedRunId || DASHBOARD_SESSION_ID, debugFrame.name, debugFrame.ordinal, debugFrame);
    }

    switch (frame.frame.case) {
      case 'hello':
        dispatch(dashboardSlice.actions.setConnectionId(frame.frame.value.connectionId));
        this.subscribe(DASHBOARD_SESSION_ID, 0);
        return;

      case 'snapshot': {
        const snapshot = frame.frame.value;
        const ordinal = numberFromBigInt(snapshot.snapshotOrdinal);
        const entities = parseSnapshotEntities(snapshot);

        recordSnapshotDebug(snapshot.sessionId, ordinal, entities.length, entities);
        dispatch(dashboardSlice.actions.applySnapshot({ entities, ordinal }));
        this.hydratedSessions.add(snapshot.sessionId);
        this.flushBuffered(snapshot.sessionId, dispatch);
        dispatch(dashboardSlice.actions.setWsStatus('hydrated'));
        return;
      }

      case 'subscribed':
        return;

      case 'unsubscribed':
        this.hydratedSessions.delete(frame.frame.value.sessionId);
        this.pendingBySession.delete(frame.frame.value.sessionId);
        return;

      case 'uiEvent': {
        const uiEvent = frame.frame.value;
        if (!this.hydratedSessions.has(uiEvent.sessionId)) {
          const pending = this.pendingBySession.get(uiEvent.sessionId) ?? [];
          pending.push(uiEvent);
          this.pendingBySession.set(uiEvent.sessionId, pending.slice(-500));
          return;
        }
        this.applyUIEvent(uiEvent, dispatch);
        return;
      }

      case 'error':
        dispatch(dashboardSlice.actions.setWsStatus('error'));
        return;

      case 'pong':
      case 'ping':
      default:
        return;
    }
  }

  private applyUIEvent(frame: UiEventFrame, dispatch: AppDispatch): void {
    dispatch(dashboardSlice.actions.pushDebugEvent(debugFrameFromUIEvent(frame)));

    const ordinal = numberFromBigInt(frame.eventOrdinal);
    const entities = parseUIEventEntities(frame);
    recordUIEventDebug(frame.sessionId, frame.name, ordinal, entities);
    for (const entity of entities) {
      if (entity.id) {
        dispatch(dashboardSlice.actions.upsertEntityAction({
          ...entity,
          firstOrdinal: entity.firstOrdinal || ordinal || undefined,
          lastOrdinal: ordinal || entity.lastOrdinal,
        }));
      }
    }

    if (ordinal > 0) {
      dispatch(dashboardSlice.actions.setLastOrdinal(ordinal));
    }
  }

  private flushBuffered(sessionId: string, dispatch: AppDispatch): void {
    const buffered = this.pendingBySession.get(sessionId) ?? [];
    this.pendingBySession.delete(sessionId);
    for (const next of buffered) {
      this.applyUIEvent(next, dispatch);
    }
  }

  private sendEncoded(frame: string): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(frame);
    }
  }

  private cleanup(): void {
    if (this.pingInterval) {
      clearInterval(this.pingInterval);
      this.pingInterval = null;
    }
  }
}

export function buildDashboardWsUrl(basePrefix?: string): string {
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
  const prefix = basePrefix ?? '';
  return `${proto}://${window.location.host}${prefix}/api/dashboard/ws`;
}

export const wsManager = new DashboardWsManager();
