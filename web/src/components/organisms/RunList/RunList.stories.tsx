import type { Meta, StoryObj } from '@storybook/react';
import { RunList } from './RunList';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Organisms/RunList',
  component: RunList,
  tags: ['autodocs'],
} satisfies Meta<typeof RunList>;

export default meta;
type Story = StoryObj<typeof meta>;

export const MixedStatuses: Story = {
  args: { runs: fixtures.runs, selectedRunId: 'run-1', onSelectRun: () => {} },
};

export const Empty: Story = {
  args: { runs: [], selectedRunId: null, onSelectRun: () => {} },
};
