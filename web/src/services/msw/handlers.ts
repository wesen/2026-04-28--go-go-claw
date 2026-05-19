import { http, HttpResponse } from 'msw';
import { fixtures } from './fixtures';

export const handlers = [
  // Snapshot for a run session
  http.get('/api/dashboard/sessions/:sessionId', ({ params }) => {
    const sid = String(params.sessionId);
    if (sid === 'dashboard') {
      return HttpResponse.json({
        sessionId: 'dashboard',
        snapshotOrdinal: '1',
        status: 'running',
        entities: fixtures.runs.map((r) => ({ kind: 'ClawRun', id: r.runId, tombstone: false, payload: r })),
      });
    }
    // Per-run snapshot
    const run = fixtures.runs.find((r) => r.runId === sid);
    if (!run) {
      return HttpResponse.json({ sessionId: sid, snapshotOrdinal: '0', status: 'idle', entities: [] });
    }
    return HttpResponse.json({
      sessionId: sid,
      snapshotOrdinal: '5',
      status: run.status,
      entities: [
        { kind: 'ClawRun', id: run.runId, tombstone: false, payload: run },
        { kind: 'ClawThinking', id: 'think-1', tombstone: false, payload: fixtures.thinking },
        { kind: 'ClawMessage', id: 'msg-1', tombstone: false, payload: fixtures.message },
        { kind: 'ClawToolExecution', id: 'tc-1', tombstone: false, payload: fixtures.toolExecution },
        { kind: 'ClawBashExecution', id: 'bash-1', tombstone: false, payload: fixtures.bashExecution },
      ],
    });
  }),

  // Start session
  http.post('/api/dashboard/sessions', async ({ request }) => {
    const body = (await request.json()) as Record<string, unknown>;
    const runId = (body.run_id as string) || 'run-mock';
    return HttpResponse.json({ sessionId: runId, runId, accepted: true, status: 'starting' }, { status: 202 });
  }),

  // Stop (501)
  http.post('/api/dashboard/sessions/:sessionId/stop', () =>
    HttpResponse.json({ error: 'dashboard command "stop_run" is not supported by current runtime' }, { status: 501 }),
  ),

  // Abort (501)
  http.post('/api/dashboard/sessions/:sessionId/abort', () =>
    HttpResponse.json({ error: 'dashboard command "abort_run" is not supported by current runtime' }, { status: 501 }),
  ),

  // Healthz
  http.get('/healthz', () => HttpResponse.json({ ok: true })),
];
