import type { Preview } from '@storybook/react';
import '@go-go-golems/os-core/theme';
import '@go-go-golems/os-core/desktop-theme-macos1';
import '../src/app/macos1-bridge.css';
import { initialize, mswLoader } from 'msw-storybook-addon';

// Initialize MSW in storybook
initialize();

const preview: Preview = {
  parameters: {
    msw: { handlers: [] },
  },
  loaders: [mswLoader],
  decorators: [
    (Story) => (
      <div data-widget="hypercard" className="theme-macos1">
        <Story />
      </div>
    ),
  ],
};

export default preview;
