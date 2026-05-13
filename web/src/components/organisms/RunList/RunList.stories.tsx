import type { Meta, StoryObj } from '@storybook/react';
import { RunList } from './RunList';
import type { ClawRunEntity } from '@/types';

const meta = {
  title: 'Organisms/RunList',
  component: RunList,
  tags: ['autodocs'],
} satisfies Meta<typeof RunList>;

export default meta;
type Story = StoryObj<typeof meta>;

const runs: ClawRunEntity[] = [
  { runId: 'run-1', inputDbPath: 'a.db', outputDbPath: 'out.db', agentImage: 'claw-pi-agent:latest', status: 'running', error: '', startedAtMs: Date.now() - 5000, finishedAtMs: 0, durationMs: 0, prompt: 'Inspect the database and summarize the findings.' },
  { runId: 'run-2', inputDbPath: 'b.db', outputDbPath: 'out2.db', agentImage: 'claw-pi-agent:latest', status: 'completed', error: '', startedAtMs: Date.now() - 60000, finishedAtMs: Date.now() - 40000, durationMs: 20000, prompt: 'Count rows in all tables.' },
  { runId: 'run-3', inputDbPath: 'c.db', outputDbPath: 'out3.db', agentImage: 'claw-pi-agent:latest', status: 'failed', error: 'OOM', startedAtMs: Date.now() - 120000, finishedAtMs: Date.now() - 119000, durationMs: 1000, prompt: 'Analyze the query performance.' },
];

export const MixedStatuses: Story = {
  args: { runs, selectedRunId: 'run-1', onSelectRun: () => {} },
};

export const Empty: Story = {
  args: { runs: [], selectedRunId: null, onSelectRun: () => {} },
};
