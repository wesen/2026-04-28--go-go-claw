import type { Meta, StoryObj } from '@storybook/react';
import { MessageCard } from './MessageCard';
import type { ClawMessageEntity } from '@/types';

const meta = {
  title: 'Molecules/MessageCard',
  component: MessageCard,
  tags: ['autodocs'],
} satisfies Meta<typeof MessageCard>;

export default meta;
type Story = StoryObj<typeof meta>;

const base: ClawMessageEntity = {
  messageId: 'msg-1',
  runId: 'run-1',
  role: 'assistant',
  text: 'I found 3 tables in the input database.',
  streaming: false,
  finishReason: '',
  parentMessageId: '',
  createdAtMs: Date.now(),
  updatedAtMs: Date.now(),
};

export const Finished: Story = { args: { payload: base } };

export const Streaming: Story = {
  args: { payload: { ...base, text: 'I found 3 tables in the input database. Let me inspect', streaming: true } },
};

export const WithMarkdown: Story = {
  args: {
    payload: {
      ...base,
      text: 'Here is a summary:\n\n| Table | Rows |\n|---|---|\n| users | 1,240 |\n| orders | 8,900 |\n\n```sql\nSELECT COUNT(*) FROM users;\n```',
    },
  },
};

export const UserMessage: Story = {
  args: { payload: { ...base, role: 'user', text: 'Inspect /data/input.db and summarize what you found.' } },
};

export const FinishReason: Story = {
  args: { payload: { ...base, finishReason: 'stop' } },
};

export const Empty: Story = {
  args: { payload: { ...base, text: '', streaming: true } },
};
