import type { Meta, StoryObj } from '@storybook/react';
import { RunHeader } from './RunHeader';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Organisms/RunHeader',
  component: RunHeader,
  tags: ['autodocs'],
} satisfies Meta<typeof RunHeader>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Running: Story = { args: { run: fixtures.runs[0] } };
export const Completed: Story = { args: { run: fixtures.runs[1] } };
export const Failed: Story = { args: { run: fixtures.runs[2] } };
