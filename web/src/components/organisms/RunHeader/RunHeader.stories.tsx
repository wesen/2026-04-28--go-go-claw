import type { Meta, StoryObj } from '@storybook/react';
import { RunHeader } from './RunHeader';
import type { ClawRunEntity } from '@/types';

const meta = {
  title: 'Organisms/RunHeader',
  component: RunHeader,
  tags: ['autodocs'],
} satisfies Meta<typeof RunHeader>;

export default meta;
type Story = StoryObj<typeof meta>;

const base: ClawRunEntity = {
  runId: 'run-1', inputDbPath: 'tmp/input.db', outputDbPath: 'tmp/output.db',
  agentImage: 'claw-pi-agent:latest', status: 'running', error: '',
  startedAtMs: Date.now() - 5000, finishedAtMs: 0, durationMs: 0,
  prompt: 'Inspect /data/input.db and summarize what you found.',
};

export const Running: Story = { args: { run: base } };
export const Failed: Story = { args: { run: { ...base, status: 'failed', error: 'OOM' } } };
