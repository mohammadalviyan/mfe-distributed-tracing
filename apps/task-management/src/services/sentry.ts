import * as Sentry from '@sentry/react';
import { BrowserTracing } from '@sentry/react';

/**
 * Initialize Sentry with distributed tracing support
 */
export function initSentry() {
  const dsn = import.meta.env.VITE_SENTRY_DSN;
  
  if (!dsn) {
    console.warn('Sentry DSN not configured. Tracing disabled.');
    return;
  }

  Sentry.init({
    dsn,
    environment: import.meta.env.VITE_SENTRY_ENVIRONMENT || 'development',
    release: import.meta.env.VITE_SENTRY_RELEASE || '1.0.0',
    
    // Distributed tracing configuration
    integrations: [
      new BrowserTracing({
        // URLs to trace
        tracePropagationTargets: [
          'localhost',
          import.meta.env.VITE_API_URL,
          /^https:\/\/yourserver\.io\/api/,
        ],
        
        // Trace idle timeout
        idleTimeout: 1000,
        
        // Start span immediately
        startTransactionOnLocationChange: true,
        startTransactionOnPageLoad: true,
      }),
      
      // React error boundary integration
      new Sentry.Replay({
        maskAllText: false,
        blockAllMedia: false,
      }),
    ],
    
    // Performance monitoring
    tracesSampleRate: getTraceSampleRate(),
    
    // Session replay
    replaysSessionSampleRate: 0.1,
    replaysOnErrorSampleRate: 1.0,
    
    // Custom error handling
    beforeSend: (event, hint) => {
      // Add custom context
      if (event.contexts) {
        event.contexts.app = {
          ...event.contexts.app,
          service: 'task-management',
        };
      }
      
      // Don't send events in development if no DSN
      if (import.meta.env.DEV && !dsn) {
        console.log('Sentry Event:', event, hint);
        return null;
      }
      
      return event;
    },
    
    // Custom transaction processing
    beforeSendTransaction: (transaction) => {
      // Set custom transaction names
      if (transaction.transaction === '/') {
        transaction.transaction = 'task.list';
      }
      
      return transaction;
    },
  });
}

/**
 * Get environment-specific sample rate
 */
function getTraceSampleRate(): number {
  const env = import.meta.env.VITE_SENTRY_ENVIRONMENT;
  
  switch (env) {
    case 'development':
      return 1.0; // 100% in development
    case 'staging':
      return 0.1; // 10% in staging
    case 'production':
      return 0.01; // 1% in production
    default:
      return 1.0;
  }
}

/**
 * Set user context for Sentry
 */
export function setSentryUser(userId: string, email?: string) {
  Sentry.setUser({
    id: userId,
    email,
  });
}

/**
 * Add custom context to Sentry
 */
export function setSentryContext(key: string, context: Record<string, any>) {
  Sentry.setContext(key, context);
}

/**
 * Capture an exception with additional context
 */
export function captureException(error: Error, context?: Record<string, any>) {
  Sentry.withScope((scope) => {
    if (context) {
      Object.entries(context).forEach(([key, value]) => {
        scope.setContext(key, value);
      });
    }
    Sentry.captureException(error);
  });
}