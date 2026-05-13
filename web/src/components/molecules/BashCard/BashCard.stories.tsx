import type { Meta, StoryObj } from '@storybook/react';
import { BashCard } from './BashCard';
import type { ClawBashExecutionEntity } from '@/types';

const meta = {
  title: 'Molecules/BashCard',
  component: BashCard,
  tags: ['autodocs'],
} satisfies Meta<typeof BashCard>;

export default meta;
type Story = StoryObj<typeof meta>;

const base: ClawBashExecutionEntity = {
  executionId: 'bash-1',
  runId: 'run-1',
  command: 'ls -la /data',
  output: 'total 24\ndrwxr-xr-x 3 root root 4096 May 12 14:00 .\ndrwxr-xr-x 3 root root 4096 May 12 14:00 ..\n-rw-r--r-- 1 root root 8192 May 12 14:00 input.db',
  exitCode: 0,
  executedAtMs: Date.now(),
};

export const Success: Story = { args: { payload: base } };
export const Failed: Story = { args: { payload: { ...base, exitCode: 1, output: 'ls: cannot access /data: No such file or directory' } } };
export const LongOutput: Story = {
  args: { payload: { ...base, output: Array.from({ length: 50 }, (_, i) => `file_${i}.db  ${1000 + i}K`).join('\n') } },
};
