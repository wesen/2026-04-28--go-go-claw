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
  { kind: 'ClawThinking', id: 'think-1', tombstone: false, payload: fixtures.thinking as any, firstOrdinal: 1, lastOrdinal: 2 },
  { kind: 'ClawMessage', id: 'msg-1', tombstone: false, payload: fixtures.message as any, firstOrdinal: 6, lastOrdinal: 6 },
  { kind: 'ClawToolExecution', id: 'tc-1', tombstone: false, payload: fixtures.toolExecution as any, firstOrdinal: 3, lastOrdinal: 5 },
  { kind: 'ClawBashExecution', id: 'bash-1', tombstone: false, payload: fixtures.bashExecution as any, firstOrdinal: 4, lastOrdinal: 4 },
].sort((a, b) => (a.firstOrdinal ?? 0) - (b.firstOrdinal ?? 0));

const interleavedEntities: TimelineEntity[] = [
  {
    kind: 'ClawThinking',
    id: 'think-plan',
    tombstone: false,
    firstOrdinal: 10,
    lastOrdinal: 10,
    payload: {
      ...fixtures.thinking,
      messageId: 'think-plan',
      text: 'I will inspect the input and output schemas before writing final rows.\n\n```sql\n.schema\n```',
    } as any,
  },
  {
    kind: 'ClawToolExecution',
    id: 'call-schema',
    tombstone: false,
    firstOrdinal: 11,
    lastOrdinal: 13,
    payload: {
      ...fixtures.toolExecution,
      toolCallId: 'call-schema',
      toolName: 'bash',
      input: '{"command":"sqlite3 /data/input.db \\".schema\\""}',
      result: '{"content":[{"type":"text","text":"CREATE TABLE products (id TEXT PRIMARY KEY, sku TEXT, name TEXT);\\nCREATE TABLE inventory (product_id TEXT, warehouse_id TEXT, on_hand INTEGER);"}]}',
    } as any,
  },
  {
    kind: 'ClawThinking',
    id: 'think-after-tool',
    tombstone: false,
    firstOrdinal: 14,
    lastOrdinal: 14,
    payload: {
      ...fixtures.thinking,
      messageId: 'think-after-tool',
      text: '- Products and inventory are present.\n- Next I should compute stockout risk.\n- Then I should write purchase orders using explicit columns.',
    } as any,
  },
  {
    kind: 'ClawMessage',
    id: 'msg-final',
    tombstone: false,
    firstOrdinal: 20,
    lastOrdinal: 20,
    payload: {
      ...fixtures.message,
      messageId: 'msg-final',
      text: 'All results have been written to `/data/output.db`. The generated purchase orders use the required output schema.',
    } as any,
  },
].sort((a, b) => (a.firstOrdinal ?? 0) - (b.firstOrdinal ?? 0));

export const FullRun: Story = { args: { entities } };
export const InterleavedThinkingToolAndMessage: Story = { args: { entities: interleavedEntities } };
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
