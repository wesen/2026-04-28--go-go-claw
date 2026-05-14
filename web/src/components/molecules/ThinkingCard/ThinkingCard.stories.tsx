import type { Meta, StoryObj } from '@storybook/react';
import { ThinkingCard } from './ThinkingCard';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Molecules/ThinkingCard',
  component: ThinkingCard,
  tags: ['autodocs'],
} satisfies Meta<typeof ThinkingCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const DefaultExpanded: Story = { args: { payload: fixtures.thinking } };
export const Collapsed: Story = { args: { payload: fixtures.thinking, defaultCollapsed: true } };
export const Markdown: Story = {
  args: {
    payload: {
      ...fixtures.thinking,
      text: 'I need to inspect the database before writing results.\n\n- Check the input schema.\n- Check the output schema.\n- Use explicit column inserts.\n\n```sql\nPRAGMA table_info(purchase_orders);\nSELECT * FROM inventory LIMIT 5;\n```',
    },
  },
};
export const Streaming: Story = { args: { payload: { ...fixtures.thinking, text: 'I need to check the', streaming: true }, defaultCollapsed: false } };
export const Empty: Story = { args: { payload: { ...fixtures.thinking, text: '', streaming: true }, defaultCollapsed: false } };
