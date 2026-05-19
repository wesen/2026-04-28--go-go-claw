import React from 'react';
import { createRoot } from 'react-dom/client';
import '@go-go-golems/os-core/theme';
import '@go-go-golems/os-core/desktop-theme-macos1';
import './app/macos1-bridge.css';
import { store } from './store/store';
import { Provider } from 'react-redux';
import { App } from './App';

createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <Provider store={store}>
      <App />
    </Provider>
  </React.StrictMode>,
);
