import type { Meta, StoryObj } from '@storybook/react';
import { MarkdownRenderer } from './MarkdownRenderer';

const meta = {
  title: 'Molecules/MarkdownRenderer',
  component: MarkdownRenderer,
  tags: ['autodocs'],
} satisfies Meta<typeof MarkdownRenderer>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Plain: Story = { args: { content: 'Hello world, this is a simple paragraph.' } };

export const WithTable: Story = {
  args: {
    content: '| Table | Rows |\n|---|---|\n| users | 1,240 |\n| orders | 8,900 |',
  },
};

export const WithCode: Story = {
  args: {
    content: '```sql\nSELECT COUNT(*) FROM users;\n```',
  },
};

export const Mixed: Story = {
  args: {
    content: 'Summary:\n\n- Found **3 tables**\n- `users` has 1240 rows\n\n```json\n{"status": "ok"}\n```',
  },
};
