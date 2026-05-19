import { http, HttpResponse, delay } from 'msw';
import { presetFixtures } from './presetFixtures';

export const presetHandlers = [
  // List all presets
  http.get('/api/dashboard/presets', async () => {
    await delay(200);
    return HttpResponse.json(presetFixtures.presetListJson);
  }),

  // Get a single preset
  http.get('/api/dashboard/presets/:presetId', async ({ params }) => {
    await delay(150);
    const preset = presetFixtures.presets.find((p) => p.id === params.presetId);
    if (!preset) {
      return HttpResponse.json({ error: 'Preset not found' }, { status: 404 });
    }
    return HttpResponse.json({ schemaVersion: 1, preset });
  }),

  // Preview a preset
  http.post('/api/dashboard/presets/:presetId/preview', async ({ params, request }) => {
    await delay(400);
    const presetId = String(params.presetId);
    const body = (await request.json()) as Record<string, unknown>;
    const parameters = (body.parameters as Record<string, unknown>) ?? {};

    // Simulate validation
    if (!parameters.task || String(parameters.task).trim() === '') {
      return HttpResponse.json(presetFixtures.previewInvalidJson, { status: 400 });
    }

    // Return warning variant if minimum_amount is very high
    const minAmount = Number(parameters.minimum_amount_cents ?? 0);
    if (minAmount > 100000) {
      return HttpResponse.json(presetFixtures.previewWithWarningsJson);
    }

    // Return the matching preset's preview data
    const preset = presetFixtures.presets.find((p) => p.id === presetId);
    if (!preset) {
      return HttpResponse.json({ error: 'Preset not found' }, { status: 404 });
    }

    return HttpResponse.json({
      ...presetFixtures.previewJson,
      presetId,
      renderedPrompt: presetFixtures.preview.renderedPrompt,
    });
  }),

  // Start a preset run
  http.post('/api/dashboard/presets/:presetId/start', async ({ params }) => {
    await delay(300);
    const presetId = String(params.presetId);
    const preset = presetFixtures.presets.find((p) => p.id === presetId);
    if (!preset) {
      return HttpResponse.json({ error: 'Preset not found' }, { status: 404 });
    }

    const runId = `run_${Date.now()}_${presetId.replace(/-/g, '_')}`;
    return HttpResponse.json({
      ...presetFixtures.startResponseJson,
      sessionId: runId,
      runId,
      preset: {
        schemaVersion: 1,
        id: preset.id,
        version: preset.version,
        inputDbPath: `.claw-runs/preset-runs/${runId}/input.db`,
        outputDbPath: `.claw-runs/preset-runs/${runId}/output.db`,
      },
    });
  }),
];
