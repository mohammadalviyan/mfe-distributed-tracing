import React from 'react';
import ReactDOM from 'react-dom/client';
import * as Sentry from '@sentry/react';
import App from './App';
import { initSentry } from './services/sentry';
import './index.css';

// Initialize Sentry before React
initSentry();

// Create root with Sentry error boundary
const root = ReactDOM.createRoot(
  document.getElementById('root') as HTMLElement
);

root.render(
  <React.StrictMode>
    <Sentry.ErrorBoundary fallback={({ error }) => (
      <div style={{ 
        padding: '2rem', 
        textAlign: 'center',
        minHeight: '100vh',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center'
      }}>
        <h1>An error has occurred</h1>
        <p>The error has been reported and we're working on it.</p>
        <button onClick={() => window.location.reload()}>
          Reload page
        </button>
        {import.meta.env.DEV && (
          <details style={{ marginTop: '2rem', textAlign: 'left' }}>
            <summary>Error details</summary>
            <pre>{error?.toString()}</pre>
          </details>
        )}
      </div>
    )} showDialog>
      <App />
    </Sentry.ErrorBoundary>
  </React.StrictMode>
);