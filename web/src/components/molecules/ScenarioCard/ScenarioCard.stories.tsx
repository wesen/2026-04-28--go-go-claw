import type { Meta, StoryObj } from '@storybook/react';
import { ScenarioCard } from './ScenarioCard';
import { presetFixtures } from '@/services/msw/presetFixtures';

const meta: Meta<typeof ScenarioCard> = {
  title: 'Molecules/ScenarioCard',
  component: ScenarioCard,
  tags: ['autodocs'],
};

export default meta;
type Story = StoryObj<typeof ScenarioCard>;

const invoicePreset = presetFixtures.presets[0];
const supportPreset = presetFixtures.presets[1];

export const Default: Story = {
  args: {
    preset: invoicePreset,
    onSelect: (id) => console.log('selected', id),
  },
};

export const Selected: Story = {
  args: {
    preset: invoicePreset,
    selected: true,
    onSelect: (id) => console.log('selected', id),
  },
};

export const Disabled: Story = {
  args: {
    preset: invoicePreset,
    disabled: true,
  },
};

export const LongDescription: Story = {
  args: {
    preset: {
      ...invoicePreset,
      summary:
        'Find overdue invoices that have been outstanding for more than 30 days above a configurable amount threshold, analyze the customer payment history and communication notes, then draft personalized collection email actions for the account management team to review and send.',
    },
  },
};

export const EasyDifficulty: Story = {
  args: {
    preset: supportPreset,
  },
};

export const MultipleCards: Story = {
  render: () => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '6px', maxWidth: 220 }}>
      {presetFixtures.presets.map((p) => (
        <ScenarioCard key={p.id} preset={p} onSelect={(id) => console.log('selected', id)} />
      ))}
    </div>
  ),
};
