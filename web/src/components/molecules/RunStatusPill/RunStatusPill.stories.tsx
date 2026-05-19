import type { Meta, StoryObj } from '@storybook/react';
import { RunStatusPill } from './RunStatusPill';

const meta = {
  title: 'Molecules/RunStatusPill',
  component: RunStatusPill,
  tags: ['autodocs'],
} satisfies Meta<typeof RunStatusPill>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Running: Story = { args: { status: 'running' } };
export const Completed: Story = { args: { status: 'completed' } };
export const Failed: Story = { args: { status: 'failed' } };

export const All: Story = {
  render: () => (
    <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
      {['idle', 'starting', 'running', 'completed', 'failed', 'canceled'].map((s) => (
        <RunStatusPill key={s} status={s} />
      ))}
    </div>
  ),
};
