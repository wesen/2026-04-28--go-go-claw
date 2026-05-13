import type { Meta, StoryObj } from '@storybook/react';
import { http, HttpResponse, delay } from 'msw';
import { ScenarioLauncher } from './ScenarioLauncher';
import { presetFixtures } from '@/services/msw/presetFixtures';
import type { PresetPreviewResponse } from '@/types';

const meta: Meta<typeof ScenarioLauncher> = {
  title: 'Organisms/ScenarioLauncher',
  component: ScenarioLauncher,
  tags: ['autodocs'],
};

export default meta;
type Story = StoryObj<typeof ScenarioLauncher>;

// ─── Static stories (no MSW, props-driven) ──────────────────────────────────

export const InvoiceAuditHappyPath: Story = {
  args: {
    presets: presetFixtures.presets,
    onPreview: async (presetId, parameters) => {
      console.log('preview', presetId, parameters);
      await new Promise((r) => setTimeout(r, 300));
      return presetFixtures.preview;
    },
    onStartRun: async (presetId, parameters) => {
      console.log('start', presetId, parameters);
      await new Promise((r) => setTimeout(r, 500));
      alert(`Started run for ${presetId}`);
    },
  },
};

export const EmptyCatalog: Story = {
  args: {
    presets: [],
  },
};

export const LoadingCatalog: Story = {
  args: {
    presets: [],
    loading: true,
  },
};

export const MobileViewport: Story = {
  args: {
    presets: presetFixtures.presets,
    onPreview: async () => presetFixtures.preview,
    onStartRun: async () => {},
  },
  parameters: {
    viewport: {
      defaultViewport: 'mobile1',
    },
  },
};

// ─── MSW-backed stories ─────────────────────────────────────────────────────

export const MswHappyPath: Story = {
  args: {
    presets: presetFixtures.presets,
    onPreview: async (presetId, parameters) => {
      const resp = await fetch(`/api/dashboard/presets/${presetId}/preview`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ parameters }),
      });
      return resp.json() as Promise<PresetPreviewResponse>;
    },
    onStartRun: async (presetId, parameters) => {
      const resp = await fetch(`/api/dashboard/presets/${presetId}/start`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ parameters }),
      });
      const data = await resp.json();
      console.log('started run:', data);
    },
  },
  parameters: {
    msw: {
      handlers: [
        http.post('/api/dashboard/presets/:presetId/preview', async ({ request, params }) => {
          await delay(400);
          const body = (await request.json()) as Record<string, unknown>;
          const parameters = (body.parameters as Record<string, unknown>) ?? {};
          if (!parameters.task || String(parameters.task).trim() === '') {
            return HttpResponse.json(presetFixtures.previewInvalid);
          }
          return HttpResponse.json(presetFixtures.preview);
        }),
        http.post('/api/dashboard/presets/:presetId/start', async () => {
          await delay(300);
          return HttpResponse.json(presetFixtures.startResponse);
        }),
      ],
    },
  },
};

export const PreviewError: Story = {
  args: {
    presets: presetFixtures.presets,
    onPreview: async () => {
      throw new Error('Network error: preview failed');
    },
    onStartRun: async () => {},
  },
};

export const StartError: Story = {
  args: {
    presets: presetFixtures.presets,
    onPreview: async () => presetFixtures.preview,
    onStartRun: async () => {
      throw new Error('Network error: start failed');
    },
  },
};
