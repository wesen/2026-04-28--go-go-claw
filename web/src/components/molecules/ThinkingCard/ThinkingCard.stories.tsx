import type { Meta, StoryObj } from '@storybook/react';
import { ThinkingCard } from './ThinkingCard';
import type { ClawThinkingEntity } from '@/types';

const meta = {
  title: 'Molecules/ThinkingCard',
  component: ThinkingCard,
  tags: ['autodocs'],
} satisfies Meta<typeof ThinkingCard>;

export default meta;
type Story = StoryObj<typeof meta>;

const base: ClawThinkingEntity = {
  messageId: 'think-1',
  runId: 'run-1',
  text: 'Let me analyze the database schema first. I see three tables: users, orders, and products. I should check the row counts and foreign key relationships before making recommendations.',
  streaming: false,
  parentMessageId: '',
};

export const Collapsed: Story = { args: { payload: base } };
export const Expanded: Story = { args: { payload: base, defaultCollapsed: false } };
export const Streaming: Story = { args: { payload: { ...base, text: 'I need to check the', streaming: true }, defaultCollapsed: false } };
export const Empty: Story = { args: { payload: { ...base, text: '', streaming: true }, defaultCollapsed: false } };
