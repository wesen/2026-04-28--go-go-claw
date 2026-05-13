import type { Meta, StoryObj } from '@storybook/react';
import { RawFrameCard } from './RawFrameCard';
import type { ClawRawFrameEntity } from '@/types';

const meta = {
  title: 'Molecules/RawFrameCard',
  component: RawFrameCard,
  tags: ['autodocs'],
} satisfies Meta<typeof RawFrameCard>;

export default meta;
type Story = StoryObj<typeof meta>;

const base: ClawRawFrameEntity = {
  frameId: 'rf-1',
  runId: 'run-1',
  frameType: 'compaction_progress',
  rawJson: '{"type":"compaction_progress","percent":42,"table":"users"}',
  observedAtMs: Date.now(),
};

export const Default: Story = { args: { payload: base } };
export const Unparsed: Story = { args: { payload: { ...base, rawJson: 'not-json-content' } } };
