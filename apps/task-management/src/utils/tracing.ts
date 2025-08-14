import * as Sentry from '@sentry/react';
import React from 'react';

/**
 * Start a new span for an operation
 */
export function startSpan<T>(
  op: string,
  description: string,
  callback: (span: Sentry.Span | undefined) => T
): T {
  const transaction = Sentry.getCurrentHub().getScope()?.getTransaction();
  
  if (!transaction) {
    // No active transaction, execute without span
    return callback(undefined);
  }
  
  const span = transaction.startChild({
    op,
    description,
  });
  
  try {
    const result = callback(span);
    
    // Handle promises
    if (result instanceof Promise) {
      return result.finally(() => {
        span.finish();
      }) as any;
    }
    
    span.finish();
    return result;
  } catch (error) {
    span.setStatus('internal_error');
    span.finish();
    throw error;
  }
}

/**
 * Measure component render performance
 */
export function measureComponentPerformance(componentName: string) {
  return function <T extends React.ComponentType<any>>(Component: T): T {
    const MeasuredComponent = (props: any) => {
      React.useEffect(() => {
        const transaction = Sentry.getCurrentHub().getScope()?.getTransaction();
        if (transaction) {
          const span = transaction.startChild({
            op: 'react.component',
            description: `${componentName} render`,
          });
          
          return () => {
            span.finish();
          };
        }
      }, []);
      
      return React.createElement(Component, props);
    };
    
    MeasuredComponent.displayName = `Measured(${componentName})`;
    return MeasuredComponent as T;
  };
}

/**
 * Create a traced async function
 */
export function createTracedFunction<T extends (...args: any[]) => Promise<any>>(
  fn: T,
  op: string,
  getDescription?: (...args: Parameters<T>) => string
): T {
  return (async (...args: Parameters<T>) => {
    const description = getDescription ? getDescription(...args) : op;
    
    return startSpan(op, description, async (span) => {
      try {
        const result = await fn(...args);
        span?.setStatus('ok');
        return result;
      } catch (error) {
        span?.setStatus('internal_error');
        span?.setData('error', error);
        throw error;
      }
    });
  }) as T;
}

/**
 * Hook to track user interactions
 */
export function useInteractionTracking(interactionName: string) {
  return React.useCallback((eventData?: Record<string, any>) => {
    const transaction = Sentry.startTransaction({
      name: interactionName,
      op: 'user.interaction',
      data: eventData,
    });
    
    Sentry.getCurrentHub().configureScope((scope) => {
      scope.setSpan(transaction);
    });
    
    // Finish transaction after a short delay
    setTimeout(() => {
      transaction.finish();
    }, 100);
  }, [interactionName]);
}