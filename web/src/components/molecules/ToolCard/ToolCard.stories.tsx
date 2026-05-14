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
export const BashArgumentsAndResult: Story = {
  args: {
    payload: {
      ...fixtures.toolExecution,
      toolName: 'bash',
      input: '{"command":"sqlite3 /data/input.db \\".schema\\""}',
      result: '{"content":[{"type":"text","text":"CREATE TABLE products (id TEXT PRIMARY KEY, sku TEXT, name TEXT);\\nCREATE TABLE inventory (product_id TEXT, warehouse_id TEXT, on_hand INTEGER);"}],"details":{}}',
    },
  },
};
export const Running: Story = { args: { payload: { ...fixtures.toolExecution, status: 'running', result: '', durationMs: 0 } } };
export const Failed: Story = { args: { payload: { ...fixtures.toolExecution, status: 'failed', result: 'Permission denied', durationMs: 50 } } };
export const LongOutput: Story = {
  args: {
    payload: { ...fixtures.toolExecution, result: Array.from({ length: 40 }, (_, i) => `line ${i + 1}: ${'x'.repeat(60)}`).join('\n') },
  },
};
