import type { Meta, StoryObj } from '@storybook/react';
import { ParameterField } from './ParameterField';
import type { ParameterSpec } from '@/types';

const meta: Meta<typeof ParameterField> = {
  title: 'Molecules/ParameterField',
  component: ParameterField,
  tags: ['autodocs'],
};

export default meta;
type Story = StoryObj<typeof ParameterField>;

const textareaSpec: ParameterSpec = {
  name: 'task',
  label: 'Task',
  type: 'textarea',
  required: true,
  placeholder: 'Describe what the agent should do...',
};

const numberSpec: ParameterSpec = {
  name: 'minimum_amount_cents',
  label: 'Minimum amount',
  type: 'number',
  min: 0,
  description: 'Only flag invoices above this amount (in cents).',
};

const booleanSpec: ParameterSpec = {
  name: 'include_email_drafts',
  label: 'Include email drafts',
  type: 'boolean',
};

const selectSpec: ParameterSpec = {
  name: 'tone',
  label: 'Tone',
  type: 'select',
  options: [
    { value: 'professional', label: 'Professional' },
    { value: 'friendly', label: 'Friendly' },
    { value: 'urgent', label: 'Urgent' },
  ],
};

const stringSpec: ParameterSpec = {
  name: 'name',
  label: 'Name',
  type: 'string',
  placeholder: 'Enter a name...',
};

export const Textarea: Story = {
  args: {
    spec: textareaSpec,
    value: 'Find overdue invoices above $500 and draft next actions.',
    onChange: (name, value) => console.log(name, value),
  },
};

export const TextareaEmpty: Story = {
  args: {
    spec: textareaSpec,
    value: '',
    onChange: (name, value) => console.log(name, value),
  },
};

export const Number: Story = {
  args: {
    spec: numberSpec,
    value: 50000,
    onChange: (name, value) => console.log(name, value),
  },
};

export const Boolean: Story = {
  args: {
    spec: booleanSpec,
    value: true,
    onChange: (name, value) => console.log(name, value),
  },
};

export const Select: Story = {
  args: {
    spec: selectSpec,
    value: 'professional',
    onChange: (name, value) => console.log(name, value),
  },
};

export const StringInput: Story = {
  args: {
    spec: stringSpec,
    value: '',
    onChange: (name, value) => console.log(name, value),
  },
};

export const ValidationError: Story = {
  args: {
    spec: textareaSpec,
    value: '',
    error: 'Task is required.',
    onChange: (name, value) => console.log(name, value),
  },
};

export const AllTypes: Story = {
  render: () => {
    const handleChange = (name: string, value: unknown) => console.log(name, value);
    return (
      <div style={{ maxWidth: 320, display: 'flex', flexDirection: 'column', gap: 4 }}>
        <ParameterField spec={textareaSpec} value="Sample task text" onChange={handleChange} />
        <ParameterField spec={numberSpec} value={50000} onChange={handleChange} />
        <ParameterField spec={booleanSpec} value={true} onChange={handleChange} />
        <ParameterField spec={selectSpec} value="professional" onChange={handleChange} />
        <ParameterField spec={stringSpec} value="test name" onChange={handleChange} />
      </div>
    );
  },
};
