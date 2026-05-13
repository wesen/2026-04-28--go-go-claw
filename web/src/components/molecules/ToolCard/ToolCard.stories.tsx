import type { Meta, StoryObj } from '@storybook/react';
import { ToolCard } from './ToolCard';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Molecules/ToolCard',
  component: ToolCard,
  tags: ['autodocs'],
} satisfies Meta<typeof ToolCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Completed: Story = { args: { payload: fixtures.toolExecution } };
export const Running: Story = { args: { payload: { ...fixtures.toolExecution, status: 'running', result: '', durationMs: 0 } } };
export const Failed: Story = { args: { payload: { ...fixtures.toolExecution, status: 'failed', result: 'Permission denied', durationMs: 50 } } };
export const LongOutput: Story = {
  args: {
    payload: { ...fixtures.toolExecution, result: Array.from({ length: 40 }, (_, i) => `line ${i + 1}: ${'x'.repeat(60)}`).join('\n') },
  },
};
