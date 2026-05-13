import type { Meta, StoryObj } from '@storybook/react';
import { RawFrameCard } from './RawFrameCard';
import { fixtures } from '../../../services/msw/fixtures';

const meta = {
  title: 'Molecules/RawFrameCard',
  component: RawFrameCard,
  tags: ['autodocs'],
} satisfies Meta<typeof RawFrameCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: { payload: fixtures.rawFrame } };
export const Unparsed: Story = { args: { payload: { ...fixtures.rawFrame, rawJson: 'not-json-content' } } };
