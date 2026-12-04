import React from 'react';
import { createRoot } from 'react-dom/client';
import { AppProvider } from './core/di/AppProvider';
import { App } from './App';
import './styles/tokens.css';
import './styles/global.css';
import './styles/layout.css';
import './styles/header.css';
import './styles/stationList.css';
import './styles/map.css';
import './styles/stationForm.css';
import './styles/eventFeed.css';
import './styles/toast.css';

createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <AppProvider>
      <App />
    </AppProvider>
  </React.StrictMode>
);
