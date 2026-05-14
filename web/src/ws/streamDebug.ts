export type ClawStreamDebugEntry = {
  id: number;
  timestamp: number;
  type: string;
  sessionId?: string;
  runId?: string;
  ordinal?: number;
  name?: string;
  size?: number;
  preview?: string;
  raw?: string;
  frame?: unknown;
  entity?: unknown;
  [key: string]: unknown;
};

declare global {
  interface Window {
    __clawStreamDebug?: {
      entries: typeof getStreamDebugEntries;
      clear: typeof clearStreamDebugEntries;
      enable: () => void;
      disable: () => void;
      toggle: typeof toggleStreamDebug;
      downloadJSON: typeof downloadFrontendDebugJSON;
    };
  }
}

const STORAGE_KEY = 'claw.debugStream';
const MAX_ENTRIES = 20_000;
let nextId = 1;
let entries: ClawStreamDebugEntry[] = [];
let memoryEnabled = false;

function localStorageAvailable(): Storage | null {
  try {
    return typeof window !== 'undefined' ? window.localStorage : null;
  } catch {
    return null;
  }
}

export function streamDebugEnabled(): boolean {
  const storage = localStorageAvailable();
  if (!storage) return memoryEnabled;
  return storage.getItem(STORAGE_KEY) === '1';
}

export function setStreamDebugEnabled(enabled: boolean): void {
  memoryEnabled = enabled;
  const storage = localStorageAvailable();
  if (!storage) return;
  if (enabled) storage.setItem(STORAGE_KEY, '1');
  else storage.removeItem(STORAGE_KEY);
}

export function toggleStreamDebug(): boolean {
  const next = !streamDebugEnabled();
  setStreamDebugEnabled(next);
  return next;
}

export function recordStreamDebug(entry: Omit<ClawStreamDebugEntry, 'id' | 'timestamp'>): void {
  if (!streamDebugEnabled()) return;
  entries.push({ ...entry, id: nextId++, timestamp: Date.now(), type: String(entry.type) });
  if (entries.length > MAX_ENTRIES) {
    entries.splice(0, entries.length - MAX_ENTRIES);
  }
}

export function getStreamDebugEntries(): ClawStreamDebugEntry[] {
  return [...entries];
}

export function clearStreamDebugEntries(): void {
  entries = [];
  nextId = 1;
}

export function recordLifecycle(sessionId: string, event: string, extra?: Record<string, unknown>): void {
  recordStreamDebug({ type: 'ws-lifecycle', sessionId, event, ...(extra ?? {}) });
}

export function recordRawWS(sessionId: string, data: string): void {
  recordStreamDebug({ type: 'raw-ws', sessionId, size: data.length, preview: data.slice(0, 1000), raw: data });
}

export function recordParsedFrame(sessionId: string, name: string, ordinal: number, frame: unknown): void {
  recordStreamDebug({ type: 'parsed-frame', sessionId, name, ordinal, frame });
}

export function recordSnapshotDebug(sessionId: string, ordinal: number, entityCount: number, entities: unknown): void {
  recordStreamDebug({ type: 'snapshot', sessionId, ordinal, entityCount, entities });
}

export function recordUIEventDebug(sessionId: string, name: string, ordinal: number, entities: unknown): void {
  recordStreamDebug({ type: 'ui-event', sessionId, name, ordinal, entities });
}

export function frontendDebugExport(runId?: string | null): { schemaVersion: string; runId?: string; exportedAt: string; entries: ClawStreamDebugEntry[] } {
  return {
    schemaVersion: 'claw.frontendDebug.v1',
    runId: runId || undefined,
    exportedAt: new Date().toISOString(),
    entries: getStreamDebugEntries(),
  };
}

export function downloadFrontendDebugJSON(runId?: string | null): void {
  const body = JSON.stringify(frontendDebugExport(runId), null, 2);
  const filename = `claw-frontend-debug-${safeFilenamePart(runId || 'session')}.json`;
  downloadText(filename, 'application/json', body);
}

function downloadText(filename: string, contentType: string, body: string): void {
  if (typeof document === 'undefined' || typeof URL === 'undefined') return;
  const blob = new Blob([body], { type: contentType });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

function safeFilenamePart(value: string): string {
  const cleaned = value.trim().replace(/[^a-zA-Z0-9._-]+/g, '-').replace(/^-+|-+$/g, '');
  return cleaned || 'session';
}

try {
  if (typeof window !== 'undefined') {
    window.__clawStreamDebug = {
      entries: getStreamDebugEntries,
      clear: clearStreamDebugEntries,
      enable: () => setStreamDebugEnabled(true),
      disable: () => setStreamDebugEnabled(false),
      toggle: toggleStreamDebug,
      downloadJSON: downloadFrontendDebugJSON,
    };
  }
} catch {
  // Ignore non-browser runtimes.
}
