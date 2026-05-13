import type { Preview } from '@storybook/react';
import { initialize, mswLoader } from 'msw-storybook-addon';

// Initialize MSW in storybook
initialize();

const preview: Preview = {
  parameters: {
    backgrounds: { default: 'dark' },
    msw: { handlers: [] },
  },
  loaders: [mswLoader],
  decorators: [
    (Story) => (
      <div style={{ background: '#0f172a', minHeight: '100vh', padding: 16, color: '#e2e8f0', fontFamily: 'system-ui, -apple-system, sans-serif' }}>
        <Story />
      </div>
    ),
  ],
};

export default preview;
