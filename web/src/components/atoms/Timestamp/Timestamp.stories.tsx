import type { Meta, StoryObj } from '@storybook/react';
import { Timestamp } from './Timestamp';

const meta = {
  title: 'Atoms/Timestamp',
  component: Timestamp,
  tags: ['autodocs'],
} satisfies Meta<typeof Timestamp>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Now: Story = { args: { ms: Date.now() } };
export const Earlier: Story = { args: { ms: Date.now() - 3600_000 } };
export const Zero: Story = { args: { ms: 0 } };
