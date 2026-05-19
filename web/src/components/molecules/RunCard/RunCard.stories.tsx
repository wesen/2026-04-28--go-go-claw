import type { Meta, StoryObj } from '@storybook/react';
import { RunCard } from './RunCard';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Molecules/RunCard',
  component: RunCard,
  tags: ['autodocs'],
} satisfies Meta<typeof RunCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Running: Story = { args: { run: fixtures.runs[0] } };
export const Completed: Story = { args: { run: fixtures.runs[1] } };
export const Failed: Story = { args: { run: fixtures.runs[2] } };
export const Selected: Story = { args: { run: fixtures.runs[0], selected: true } };
