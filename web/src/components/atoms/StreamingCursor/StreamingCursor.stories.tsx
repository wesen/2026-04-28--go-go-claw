import type { Meta, StoryObj } from '@storybook/react';
import { StreamingCursor } from './StreamingCursor';

const meta = {
  title: 'Atoms/StreamingCursor',
  component: StreamingCursor,
  tags: ['autodocs'],
} satisfies Meta<typeof StreamingCursor>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Active: Story = { args: { active: true } };
export const Inactive: Story = { args: { active: false } };

export const Inline: Story = {
  render: () => (
    <span style={{ fontSize: 13, color: '#d1d5db' }}>
      The agent is thinking about
      <StreamingCursor />
    </span>
  ),
};
