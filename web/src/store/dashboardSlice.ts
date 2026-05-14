import { createSlice, type PayloadAction } from '@reduxjs/toolkit';
import type { TimelineEntity } from '@/types';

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
  /** Show entity ids, tool call ids, and ordinal ranges in timeline cards */
  showEntityIds: boolean;
  /** Debug event log (development only) */
  debugEvents: { name: string; ordinal: number; payload: string }[];
};

function timestampFromPayload(payload: Record<string, unknown>): number {
  for (const key of ['createdAtMs', 'updatedAtMs', 'startedAtMs', 'finishedAtMs', 'executedAtMs', 'observedAtMs']) {
    const value = payload[key];
    if (typeof value === 'number' && Number.isFinite(value) && value > 0) return value;
  }
  return 0;
}

const initialState: DashboardState = {
  byKind: {},
  orderByKind: {},
  selectedRunId: null,
  wsStatus: 'disconnected',
  lastOrdinal: 0,
  connectionId: null,
  showRawFrames: false,
  showEntityIds: false,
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

  const existing = state.byKind[kind][id];
  state.byKind[kind][id] = {
    ...entity,
    firstOrdinal: existing?.firstOrdinal ?? entity.firstOrdinal,
    lastOrdinal: entity.lastOrdinal ?? existing?.lastOrdinal,
    sortTimeMs: entity.sortTimeMs ?? existing?.sortTimeMs ?? timestampFromPayload(entity.payload),
  };

  if (!state.orderByKind[kind].includes(id)) {
    state.orderByKind[kind].push(id);
  }
}

function applySnapshotEntities(state: DashboardState, entities: TimelineEntity[]) {
  // Snapshot is authoritative for its session. We merge rather than clear-all
  // because the dashboard subscribes to the aggregate dashboard session and a
  // selected per-run session at the same time.
  for (const entity of entities) {
    upsertEntity(state, entity);
  }
}

export const dashboardSlice = createSlice({
  name: 'dashboard',
  initialState,
  reducers: {
    upsertEntityAction(state, action: PayloadAction<TimelineEntity>) {
      upsertEntity(state, action.payload);
    },

    applySnapshot(state, action: PayloadAction<{ entities: TimelineEntity[]; ordinal: number }>) {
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

    toggleEntityIds(state) {
      state.showEntityIds = !state.showEntityIds;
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
  toggleEntityIds,
  clearSession,
  pushDebugEvent,
} = dashboardSlice.actions;
