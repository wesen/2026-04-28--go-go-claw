import type { Meta, StoryObj } from '@storybook/react';
import { DashboardShell } from './DashboardShell';
import { http, HttpResponse } from 'msw';
import { fixtures } from '../../../services/msw/fixtures';
import type { DashboardSnapshotResponse } from '@/types';

const meta = {
  title: 'Organisms/DashboardShell/With MSW',
  component: DashboardShell,
  tags: ['autodocs'],
} satisfies Meta<typeof DashboardShell>;

export default meta;
type Story = StoryObj<typeof meta>;

export const MswSnapshot: Story = {
  args: {
    runs: [],
    selectedRunId: null,
    selectedRun: null,
    timelineEntities: [],
    wsStatus: 'hydrated',
    showRawFrames: false,
    onSelectRun: () => {},
    onStartRun: () => {},
    onToggleRawFrames: () => {},
  },
  parameters: {
    msw: {
      handlers: [
        http.get('/api/dashboard/sessions/dashboard', () => {
          const resp: DashboardSnapshotResponse = {
            sessionId: 'dashboard',
            snapshotOrdinal: '1',
            status: 'running',
            entities: fixtures.runs.map((r) => ({ kind: 'ClawRun', id: r.runId, tombstone: false, payload: r })),
          };
          return HttpResponse.json(resp);
        }),
      ],
    },
  },
};
