import type { Meta, StoryObj } from '@storybook/react';
import { Timeline } from './Timeline';
import { fixtures } from '../../../services/msw/fixtures';
import type { TimelineEntity } from '@/types';

const meta = {
  title: 'Organisms/Timeline',
  component: Timeline,
  tags: ['autodocs'],
} satisfies Meta<typeof Timeline>;

export default meta;
type Story = StoryObj<typeof meta>;

const entities: TimelineEntity[] = [
  { kind: 'ClawThinking', id: 'think-1', tombstone: false, payload: fixtures.thinking as any },
  { kind: 'ClawMessage', id: 'msg-1', tombstone: false, payload: fixtures.message as any },
  { kind: 'ClawToolExecution', id: 'tc-1', tombstone: false, payload: fixtures.toolExecution as any },
  { kind: 'ClawBashExecution', id: 'bash-1', tombstone: false, payload: fixtures.bashExecution as any },
];

export const FullRun: Story = { args: { entities } };
export const Empty: Story = { args: { entities: [] } };
export const WithRawFrames: Story = {
  args: {
    showRawFrames: true,
    entities: [
      ...entities,
      { kind: 'ClawRawFrame', id: 'rf-1', tombstone: false, payload: fixtures.rawFrame as any },
    ],
  },
};
