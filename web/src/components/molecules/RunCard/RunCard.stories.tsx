import type { Meta, StoryObj } from '@storybook/react';
import { RunCard } from './RunCard';
import type { ClawRunEntity } from '@/types';

const meta = {
  title: 'Molecules/RunCard',
  component: RunCard,
  tags: ['autodocs'],
} satisfies Meta<typeof RunCard>;

export default meta;
type Story = StoryObj<typeof meta>;

const base: ClawRunEntity = {
  runId: 'run-1',
  inputDbPath: 'tmp/input.db',
  outputDbPath: 'tmp/output.db',
  agentImage: 'claw-pi-agent:latest',
  status: 'running',
  error: '',
  startedAtMs: Date.now() - 5000,
  finishedAtMs: 0,
  durationMs: 0,
  prompt: 'Inspect /data/input.db and summarize what you found.',
};

export const Running: Story = { args: { run: base } };
export const Completed: Story = { args: { run: { ...base, status: 'completed', durationMs: 12400, finishedAtMs: Date.now() } } };
export const Failed: Story = { args: { run: { ...base, status: 'failed', error: 'container exited with code 1', durationMs: 500 } } };
export const Selected: Story = { args: { run: base, selected: true } };
