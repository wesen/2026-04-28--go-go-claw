import type { Meta, StoryObj } from '@storybook/react';
import { DebugPane } from './DebugPane';

const meta = {
  title: 'Organisms/DebugPane',
  component: DebugPane,
  tags: ['autodocs'],
} satisfies Meta<typeof DebugPane>;

export default meta;
type Story = StoryObj<typeof meta>;

const events = [
  { name: 'ClawRunCreated', ordinal: 1, payload: '{"runId":"run-1"}' },
  { name: 'ClawAgentStarted', ordinal: 2, payload: '' },
  { name: 'ClawAgentTextDelta', ordinal: 3, payload: '{"text":"I found 3 tables"}' },
  { name: 'ClawToolExecutionStarted', ordinal: 4, payload: '{"toolName":"read_file"}' },
  { name: 'ClawRawFrameEvent', ordinal: 5, payload: '{"frameType":"unknown_event","rawJson":"..."}' },
];

export const Open: Story = { args: { events } };
export const Collapsed: Story = { args: { events, collapsed: true } };
export const Empty: Story = { args: { events: [] } };
