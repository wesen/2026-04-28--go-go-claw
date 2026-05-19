import type { Meta, StoryObj } from '@storybook/react';
import { MessageCard } from './MessageCard';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Molecules/MessageCard',
  component: MessageCard,
  tags: ['autodocs'],
} satisfies Meta<typeof MessageCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Finished: Story = { args: { payload: fixtures.message } };

export const Streaming: Story = {
  args: { payload: fixtures.streamingMessage },
};

export const WithMarkdown: Story = {
  args: { payload: { ...fixtures.message, text: 'Here is a summary:\n\n| Table | Rows |\n|---|---|\n| users | 1,240 |\n| orders | 8,900 |\n\n```sql\nSELECT COUNT(*) FROM users;\n```' } },
};

export const UserMessage: Story = {
  args: { payload: { ...fixtures.message, role: 'user', text: 'Inspect /data/input.db and summarize what you found.' } },
};

export const FinishReason: Story = {
  args: { payload: { ...fixtures.message, finishReason: 'stop' } },
};

export const Empty: Story = {
  args: { payload: { ...fixtures.streamingMessage, text: '' } },
};
