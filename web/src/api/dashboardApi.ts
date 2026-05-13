import type { DashboardSnapshotResponse, DashboardSessionResponse, StartRunRequest } from '@/types';

const API_BASE = '/api/dashboard';

export async function fetchSnapshot(sessionId: string): Promise<DashboardSnapshotResponse> {
  const res = await fetch(`${API_BASE}/sessions/${encodeURIComponent(sessionId)}`);
  if (!res.ok) {
    throw new Error(`snapshot fetch failed: ${res.status} ${res.statusText}`);
  }
  return res.json();
}

export async function startSession(req: StartRunRequest): Promise<DashboardSessionResponse> {
  const res = await fetch(`${API_BASE}/sessions`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(body.error ?? `start session failed: ${res.status}`);
  }
  return res.json();
}

export async function stopSession(sessionId: string): Promise<{ error?: string }> {
  const res = await fetch(`${API_BASE}/sessions/${encodeURIComponent(sessionId)}/stop`, {
    method: 'POST',
  });
  return res.json().catch(() => ({ error: 'request failed' }));
}

export async function abortSession(sessionId: string): Promise<{ error?: string }> {
  const res = await fetch(`${API_BASE}/sessions/${encodeURIComponent(sessionId)}/abort`, {
    method: 'POST',
  });
  return res.json().catch(() => ({ error: 'request failed' }));
}
