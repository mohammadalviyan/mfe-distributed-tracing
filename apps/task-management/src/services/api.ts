import * as Sentry from '@sentry/react';
import { Task, CreateTaskDto, UpdateTaskDto, TaskFilter, TaskStats, ListResponse } from '../types/task';
import { startSpan } from '../utils/tracing';

const API_BASE_URL = import.meta.env.VITE_API_URL || '';

/**
 * Custom error class for API errors
 */
export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
    public data?: any
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

/**
 * Add Sentry trace headers to request
 */
function addTraceHeaders(headers: Headers): Headers {
  const transaction = Sentry.getCurrentHub().getScope()?.getTransaction();
  
  if (transaction) {
    const traceHeader = transaction.toTraceparent();
    const dynamicSamplingContext = transaction.getDynamicSamplingContext();
    
    if (traceHeader) {
      headers.set('sentry-trace', traceHeader);
    }
    
    if (dynamicSamplingContext) {
      const baggage = Object.entries(dynamicSamplingContext)
        .map(([key, value]) => `${key}=${value}`)
        .join(',');
      
      if (baggage) {
        headers.set('baggage', baggage);
      }
    }
  }
  
  return headers;
}

/**
 * Fetch with automatic tracing and error handling
 */
async function tracedFetch(
  url: string,
  options: RequestInit = {},
  spanOp: string,
  spanDescription: string
): Promise<Response> {
  return startSpan(spanOp, spanDescription, async (span) => {
    const headers = new Headers(options.headers);
    headers.set('Content-Type', 'application/json');
    
    // Add trace headers for distributed tracing
    addTraceHeaders(headers);
    
    const startTime = Date.now();
    
    try {
      const response = await fetch(url, {
        ...options,
        headers,
      });
      
      const duration = Date.now() - startTime;
      
      // Add span data
      span?.setData('http.method', options.method || 'GET');
      span?.setData('http.url', url);
      span?.setData('http.status_code', response.status);
      span?.setData('http.response_time_ms', duration);
      
      // Extract trace ID from response
      const responseTraceId = response.headers.get('sentry-trace');
      if (responseTraceId && span) {
        span.setData('backend.trace_id', responseTraceId);
      }
      
      if (!response.ok) {
        span?.setStatus('internal_error');
        const errorData = await response.json().catch(() => ({}));
        throw new ApiError(
          response.status,
          errorData.error || `HTTP ${response.status}`,
          errorData
        );
      }
      
      span?.setStatus('ok');
      
      // Tag slow requests
      if (duration > 200) {
        span?.setTag('slow_request', 'true');
      }
      
      return response;
    } catch (error) {
      span?.setStatus('internal_error');
      span?.setData('error', error);
      
      // Capture network errors
      if (error instanceof TypeError && error.message === 'Failed to fetch') {
        Sentry.captureException(new Error('Network error: Failed to fetch'), {
          contexts: {
            api: {
              url,
              method: options.method || 'GET',
            },
          },
        });
      }
      
      throw error;
    }
  });
}

/**
 * Task API client with distributed tracing
 */
export const taskApi = {
  /**
   * Get all tasks with filtering
   */
  async getAll(filter?: TaskFilter): Promise<ListResponse<Task>> {
    const params = new URLSearchParams();
    
    if (filter?.search) {
      params.append('search', filter.search);
    }
    if (filter?.completed !== undefined) {
      params.append('completed', String(filter.completed));
    }
    if (filter?.page) {
      params.append('page', String(filter.page));
    }
    if (filter?.perPage) {
      params.append('per_page', String(filter.perPage));
    }
    
    const url = `${API_BASE_URL}/api/tasks?${params}`;
    const response = await tracedFetch(
      url,
      { method: 'GET' },
      'http.client',
      'GET /api/tasks'
    );
    
    return response.json();
  },
  
  /**
   * Get a single task by ID
   */
  async getById(id: string): Promise<Task> {
    const response = await tracedFetch(
      `${API_BASE_URL}/api/tasks/${id}`,
      { method: 'GET' },
      'http.client',
      `GET /api/tasks/:id`
    );
    
    return response.json();
  },
  
  /**
   * Create a new task
   */
  async create(data: CreateTaskDto): Promise<Task> {
    const response = await tracedFetch(
      `${API_BASE_URL}/api/tasks`,
      {
        method: 'POST',
        body: JSON.stringify(data),
      },
      'http.client',
      'POST /api/tasks'
    );
    
    return response.json();
  },
  
  /**
   * Update a task
   */
  async update(id: string, data: UpdateTaskDto): Promise<Task> {
    const response = await tracedFetch(
      `${API_BASE_URL}/api/tasks/${id}`,
      {
        method: 'PUT',
        body: JSON.stringify(data),
      },
      'http.client',
      'PUT /api/tasks/:id'
    );
    
    return response.json();
  },
  
  /**
   * Delete a task
   */
  async delete(id: string): Promise<void> {
    await tracedFetch(
      `${API_BASE_URL}/api/tasks/${id}`,
      { method: 'DELETE' },
      'http.client',
      'DELETE /api/tasks/:id'
    );
  },
  
  /**
   * Toggle task completion
   */
  async toggleComplete(id: string): Promise<Task> {
    const response = await tracedFetch(
      `${API_BASE_URL}/api/tasks/${id}/toggle`,
      { method: 'PATCH' },
      'http.client',
      'PATCH /api/tasks/:id/toggle'
    );
    
    return response.json();
  },
  
  /**
   * Batch update tasks
   */
  async batchUpdate(ids: string[], completed: boolean): Promise<{ updated: number }> {
    const response = await tracedFetch(
      `${API_BASE_URL}/api/tasks/batch`,
      {
        method: 'POST',
        body: JSON.stringify({ ids, completed }),
      },
      'http.client',
      'POST /api/tasks/batch'
    );
    
    return response.json();
  },
  
  /**
   * Get task statistics
   */
  async getStats(): Promise<TaskStats> {
    const response = await tracedFetch(
      `${API_BASE_URL}/api/tasks/stats`,
      { method: 'GET' },
      'http.client',
      'GET /api/tasks/stats'
    );
    
    return response.json();
  },
};