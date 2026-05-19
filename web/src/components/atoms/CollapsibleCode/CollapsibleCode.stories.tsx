import type { Meta, StoryObj } from '@storybook/react';
import { CollapsibleCode } from './CollapsibleCode';

const shortCode = '{\n  "tool": "read_file",\n  "path": "/etc/hosts"\n}';
const longCode = Array.from({ length: 30 }, (_, i) => `// line ${i + 1}`).join('\n');

const meta = {
  title: 'Atoms/CollapsibleCode',
  component: CollapsibleCode,
  tags: ['autodocs'],
} satisfies Meta<typeof CollapsibleCode>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Short: Story = { args: { code: shortCode } };
export const Long: Story = { args: { code: longCode, collapsedLines: 8 } };
export const Json: Story = { args: { code: JSON.stringify({ hello: 'world', count: 42 }, null, 2) } };
