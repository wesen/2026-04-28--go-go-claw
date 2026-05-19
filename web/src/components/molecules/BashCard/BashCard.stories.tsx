import type { Meta, StoryObj } from '@storybook/react';
import { BashCard } from './BashCard';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Molecules/BashCard',
  component: BashCard,
  tags: ['autodocs'],
} satisfies Meta<typeof BashCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Success: Story = { args: { payload: fixtures.bashExecution } };
export const Failed: Story = { args: { payload: { ...fixtures.bashExecution, exitCode: 1, output: 'ls: cannot access /data: No such file or directory' } } };
export const LongOutput: Story = {
  args: { payload: { ...fixtures.bashExecution, output: Array.from({ length: 50 }, (_, i) => `file_${i}.db  ${1000 + i}K`).join('\n') } },
};
