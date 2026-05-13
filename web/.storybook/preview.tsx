import type { Preview } from '@storybook/react';

const preview: Preview = {
  parameters: {
    backgrounds: { default: 'dark' },
  },
  decorators: [
    (Story) => (
      <div style={{ background: '#0f172a', minHeight: '100vh', padding: 16, color: '#e2e8f0', fontFamily: 'system-ui, -apple-system, sans-serif' }}>
        <Story />
      </div>
    ),
  ],
};

export default preview;
