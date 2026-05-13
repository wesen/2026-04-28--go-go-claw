import type { Meta, StoryObj } from '@storybook/react';
import { Timeline } from './Timeline';
import type { TimelineEntity } from '@/types';

const meta = {
  title: 'Organisms/Timeline',
  component: Timeline,
  tags: ['autodocs'],
} satisfies Meta<typeof Timeline>;

export default meta;
type Story = StoryObj<typeof meta>;

const entities: TimelineEntity[] = [
  {
    kind: 'ClawThinking',
    id: 'think-1',
    tombstone: false,
    payload: {
      messageId: 'think-1',
      runId: 'run-1',
      text: 'I need to inspect the database schema first. Let me check the available tables.',
      streaming: false,
      parentMessageId: '',
    },
  },
  {
    kind: 'ClawMessage',
    id: 'msg-1',
    tombstone: false,
    payload: {
      messageId: 'msg-1',
      runId: 'run-1',
      role: 'assistant',
      text: 'I found 3 tables in the database:\n\n| Table | Rows |\n|---|---|\n| users | 1,240 |\n| orders | 8,900 |\n| products | 340 |',
      streaming: false,
      finishReason: '',
      parentMessageId: '',
      createdAtMs: Date.now(),
      updatedAtMs: Date.now(),
    },
  },
  {
    kind: 'ClawToolExecution',
    id: 'tc-1',
    tombstone: false,
    payload: {
      toolCallId: 'tc-1',
      runId: 'run-1',
      toolName: 'read_file',
      input: '{"path": "/data/input.db"}',
      result: 'OK',
      status: 'completed',
      startedAtMs: Date.now() - 2000,
      finishedAtMs: Date.now(),
      durationMs: 2000,
    },
  },
  {
    kind: 'ClawBashExecution',
    id: 'bash-1',
    tombstone: false,
    payload: {
      executionId: 'bash-1',
      runId: 'run-1',
      command: 'sqlite3 /data/input.db ".tables"',
      output: 'users          orders         products',
      exitCode: 0,
      executedAtMs: Date.now() - 3000,
    },
  },
];

export const FullRun: Story = { args: { entities } };
export const Empty: Story = { args: { entities: [] } };
export const WithRawFrames: Story = {
  args: {
    showRawFrames: true,
    entities: [
      ...entities,
      {
        kind: 'ClawRawFrame',
        id: 'rf-1',
        tombstone: false,
        payload: {
          frameId: 'rf-1',
          runId: 'run-1',
          frameType: 'compaction_progress',
          rawJson: '{"type":"compaction_progress","percent":42}',
          observedAtMs: Date.now(),
        },
      },
    ],
  },
};
