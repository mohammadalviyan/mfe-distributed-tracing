import { useEffect } from 'react';
import * as Sentry from '@sentry/react';

export function useSentryUser(userId?: string, email?: string) {
  useEffect(() => {
    if (userId) {
      Sentry.setUser({
        id: userId,
        email,
      });
    } else {
      Sentry.setUser(null);
    }
  }, [userId, email]);
}

export function useSentryContext(context: Record<string, any>) {
  useEffect(() => {
    Object.entries(context).forEach(([key, value]) => {
      Sentry.setContext(key, value);
    });
  }, [context]);
}