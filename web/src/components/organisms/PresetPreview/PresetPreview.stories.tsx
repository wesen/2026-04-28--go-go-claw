import type { Meta, StoryObj } from '@storybook/react';
import { PresetPreview } from './PresetPreview';
import { presetFixtures } from '@/services/msw/presetFixtures';

const meta: Meta<typeof PresetPreview> = {
  title: 'Organisms/PresetPreview',
  component: PresetPreview,
  tags: ['autodocs'],
};

export default meta;
type Story = StoryObj<typeof PresetPreview>;

export const Empty: Story = {
  args: {
    preview: null,
  },
};

export const Loading: Story = {
  args: {
    preview: null,
    loading: true,
  },
};

export const InvoiceAuditPreview: Story = {
  args: {
    preview: presetFixtures.preview,
  },
};

export const WithWarnings: Story = {
  args: {
    preview: presetFixtures.previewWithWarnings,
  },
};

export const InvalidParameters: Story = {
  args: {
    preview: presetFixtures.previewInvalid,
  },
};
