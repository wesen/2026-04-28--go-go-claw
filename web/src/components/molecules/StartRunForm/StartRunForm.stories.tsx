import type { Meta, StoryObj } from '@storybook/react';
import { StartRunForm } from './StartRunForm';

const meta = {
  title: 'Molecules/StartRunForm',
  component: StartRunForm,
  tags: ['autodocs'],
} satisfies Meta<typeof StartRunForm>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: { onSubmit: () => {} },
};

export const Disabled: Story = {
  args: { onSubmit: () => {}, disabled: true },
};
