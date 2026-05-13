import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { EntityKind, TimelineEntity, SnapshotEntity } from '@/types';

// ─── State shape ─────────────────────────────────────────────────────────────

export type DashboardState = {
  /** Normalized entities by kind, then by id */
  byKind: Record<string, Record<string, TimelineEntity>>;
  /** Insertion order per kind */
  orderByKind: Record<string, string[]>;
  /** Currently selected run id (drives detail view) */
  selectedRunId: string | null;
  /** WebSocket connection status */
  wsStatus: 'disconnected' | 'connecting' | 'connected' | 'hydrated' | 'error' | 'closed';
  /** Last session-level ordinal from the server */
  lastOrdinal: number;
  /** Connection id from hello frame */
  connectionId: string | null;
  /** Show raw frames in the timeline */
  showRawFrames: boolean;
  /** Debug event log (development only) */
  debugEvents: { name: string; ordinal: number; payload: string }[];
};

const initialState: DashboardState = {
  byKind: {},
  orderByKind: {},
  selectedRunId: null,
  wsStatus: 'disconnected',
  lastOrdinal: 0,
  connectionId: null,
  showRawFrames: false,
  debugEvents: [],
};

// ─── Reducers ────────────────────────────────────────────────────────────────

function upsertEntity(state: DashboardState, entity: TimelineEntity) {
  const { kind, id } = entity;
  if (!kind || !id) return;

  if (!state.byKind[kind]) {
    state.byKind[kind] = {};
    state.orderByKind[kind] = [];
  }

  state.byKind[kind][id] = entity;

  if (!state.orderByKind[kind].includes(id)) {
    state.orderByKind[kind].push(id);
  }
}

function applySnapshotEntities(state: DashboardState, entities: SnapshotEntity[]) {
  // Snapshot is authoritative: replace current state for the session
  // We merge rather than clear-all because we may subscribe to multiple sessions
  for (const e of entities) {
    upsertEntity(state, {
      kind: e.kind as EntityKind,
      id: e.id,
      tombstone: e.tombstone ?? false,
      payload: (e.payload as Record<string, unknown>) ?? {},
    });
  }
}

export const dashboardSlice = createSlice({
  name: 'dashboard',
  initialState,
  reducers: {
    upsertEntityAction(state, action: PayloadAction<TimelineEntity>) {
      upsertEntity(state, action.payload);
    },

    applySnapshot(state, action: PayloadAction<{ entities: SnapshotEntity[]; ordinal: number }>) {
      applySnapshotEntities(state, action.payload.entities);
      state.lastOrdinal = action.payload.ordinal;
    },

    setWsStatus(state, action: PayloadAction<DashboardState['wsStatus']>) {
      state.wsStatus = action.payload;
    },

    setConnectionId(state, action: PayloadAction<string>) {
      state.connectionId = action.payload;
    },

    setLastOrdinal(state, action: PayloadAction<number>) {
      state.lastOrdinal = action.payload;
    },

    selectRun(state, action: PayloadAction<string | null>) {
      state.selectedRunId = action.payload;
    },

    toggleRawFrames(state) {
      state.showRawFrames = !state.showRawFrames;
    },

    pushDebugEvent(state, action: PayloadAction<{ name: string; ordinal: number; payload: string }>) {
      state.debugEvents.push(action.payload);
      // Keep bounded
      if (state.debugEvents.length > 200) {
        state.debugEvents = state.debugEvents.slice(-100);
      }
    },

    clearSession(state, action: PayloadAction<string>) {
      // Remove all entities belonging to a session id (by matching payload.runId)
      const sessionId = action.payload;
      for (const kind of Object.keys(state.byKind)) {
        for (const id of Object.keys(state.byKind[kind])) {
          const entity = state.byKind[kind][id];
          if (entity.payload?.runId === sessionId || id === sessionId) {
            delete state.byKind[kind][id];
            state.orderByKind[kind] = state.orderByKind[kind].filter((eid) => eid !== id);
          }
        }
      }
    },
  },
});

export const {
  upsertEntityAction,
  applySnapshot,
  setWsStatus,
  setConnectionId,
  setLastOrdinal,
  selectRun,
  toggleRawFrames,
  clearSession,
  pushDebugEvent,
} = dashboardSlice.actions;
