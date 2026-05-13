import type { Meta, StoryObj } from '@storybook/react';
import { StatusDot } from './StatusDot';

const meta = {
  title: 'Atoms/StatusDot',
  component: StatusDot,
  tags: ['autodocs'],
  argTypes: { status: { control: 'select', options: ['idle', 'starting', 'running', 'completed', 'failed', 'canceled'] } },
} satisfies Meta<typeof StatusDot>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Idle: Story = { args: { status: 'idle' } };
export const Starting: Story = { args: { status: 'starting' } };
export const Running: Story = { args: { status: 'running' } };
export const Completed: Story = { args: { status: 'completed' } };
export const Failed: Story = { args: { status: 'failed' } };
export const Canceled: Story = { args: { status: 'canceled' } };
export const Unknown: Story = { args: { status: 'deploying' } };
export const Large: Story = { args: { status: 'running', size: 14 } };

export const AllStatuses: Story = {
  render: () => (
    <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
      {['idle', 'starting', 'running', 'completed', 'failed', 'canceled'].map((s) => (
        <div key={s} style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
          <StatusDot status={s} />
          <span style={{ fontSize: 11, color: '#9ca3af' }}>{s}</span>
        </div>
      ))}
    </div>
  ),
};
