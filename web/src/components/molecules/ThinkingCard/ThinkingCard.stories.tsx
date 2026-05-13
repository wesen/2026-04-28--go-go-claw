import type { Meta, StoryObj } from '@storybook/react';
import { ThinkingCard } from './ThinkingCard';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Molecules/ThinkingCard',
  component: ThinkingCard,
  tags: ['autodocs'],
} satisfies Meta<typeof ThinkingCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Collapsed: Story = { args: { payload: fixtures.thinking } };
export const Expanded: Story = { args: { payload: fixtures.thinking, defaultCollapsed: false } };
export const Streaming: Story = { args: { payload: { ...fixtures.thinking, text: 'I need to check the', streaming: true }, defaultCollapsed: false } };
export const Empty: Story = { args: { payload: { ...fixtures.thinking, text: '', streaming: true }, defaultCollapsed: false } };
