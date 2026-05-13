import type { Meta, StoryObj } from '@storybook/react';
import { ToolCard } from './ToolCard';
import type { ClawToolExecutionEntity } from '@/types';

const meta = {
  title: 'Molecules/ToolCard',
  component: ToolCard,
  tags: ['autodocs'],
} satisfies Meta<typeof ToolCard>;

export default meta;
type Story = StoryObj<typeof meta>;

const base: ClawToolExecutionEntity = {
  toolCallId: 'tc-1',
  runId: 'run-1',
  toolName: 'read_file',
  input: '{"path": "/etc/hosts"}',
  result: '127.0.0.1 localhost',
  status: 'completed',
  startedAtMs: Date.now() - 1200,
  finishedAtMs: Date.now(),
  durationMs: 1200,
};

export const Completed: Story = { args: { payload: base } };
export const Running: Story = { args: { payload: { ...base, status: 'running', result: '', durationMs: 0 } } };
export const Failed: Story = { args: { payload: { ...base, status: 'failed', result: 'Permission denied', durationMs: 50 } } };
export const LongOutput: Story = {
  args: {
    payload: { ...base, result: Array.from({ length: 40 }, (_, i) => `line ${i + 1}: ${'x'.repeat(60)}`).join('\n') },
  },
};
