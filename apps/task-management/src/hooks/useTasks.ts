import { useState, useEffect, useCallback, useRef } from 'react';
import * as Sentry from '@sentry/react';
import { Task, TaskFilter, CreateTaskDto, UpdateTaskDto } from '../types/task';
import { taskApi, ApiError } from '../services/api';
import { startSpan } from '../utils/tracing';
import { captureException } from '../services/sentry';

interface UseTasksState {
  tasks: Task[];
  total: number;
  loading: boolean;
  error: string | null;
  creating: boolean;
  updating: Set<string>;
  deleting: Set<string>;
}

interface UseTasksReturn extends UseTasksState {
  fetchTasks: () => Promise<void>;
  createTask: (data: CreateTaskDto) => Promise<void>;
  updateTask: (id: string, data: UpdateTaskDto) => Promise<void>;
  deleteTask: (id: string) => Promise<void>;
  toggleTask: (id: string) => Promise<void>;
  batchUpdate: (ids: string[], completed: boolean) => Promise<void>;
  setFilter: (filter: Partial<TaskFilter>) => void;
  filter: TaskFilter;
}

export function useTasks(initialFilter: TaskFilter = {}): UseTasksReturn {
  const [state, setState] = useState<UseTasksState>({
    tasks: [],
    total: 0,
    loading: true,
    error: null,
    creating: false,
    updating: new Set(),
    deleting: new Set(),
  });

  const [filter, setFilterState] = useState<TaskFilter>({
    page: 1,
    perPage: 20,
    ...initialFilter,
  });
  
  const abortControllerRef = useRef<AbortController | null>(null);
  
  // Fetch tasks with tracing
  const fetchTasks = useCallback(async () => {
    return startSpan('task.fetch', 'Fetch tasks list', async (span) => {
      // Cancel previous request
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
      
      abortControllerRef.current = new AbortController();
      
      setState(prev => ({ ...prev, loading: true, error: null }));
      
      try {
        const response = await taskApi.getAll(filter);
        
        span?.setData('tasks.count', response.data.length);
        span?.setData('tasks.total', response.meta.total);
        
        // Track trace ID from backend
        if (response.meta.trace_id) {
          span?.setData('backend.trace_id', response.meta.trace_id);
        }
        
        setState(prev => ({
          ...prev,
          tasks: response.data,
          total: response.meta.total,
          loading: false,
        }));
      } catch (error) {
        if (error instanceof DOMException && error.name === 'AbortError') {
          return;
        }

        const errorMessage = error instanceof ApiError
          ? error.message
          : 'Failed to fetch tasks';

        setState(prev => ({
          ...prev,
          error: errorMessage,
          loading: false,
        }));
        
        captureException(error as Error, {
          api: {
            operation: 'fetchTasks',
            filter,
          },
        });
        
        span?.setStatus('internal_error');
      }
    });
  }, [filter]);

  // Create task with optimistic update
  const createTask = useCallback(async (data: CreateTaskDto) => {
    const transaction = Sentry.startTransaction({
      name: 'task.create',
      op: 'user.action',
    });
    
    setState(prev => ({ ...prev, creating: true, error: null }));
    
    try {
      const newTask = await taskApi.create(data);
      
      // Optimistically add to list
      setState(prev => ({
        ...prev,
        tasks: [newTask, ...prev.tasks],
        total: prev.total + 1,
        creating: false,
      }));
      
      transaction.setStatus('ok');
    } catch (error) {
      setState(prev => ({
        ...prev,
        creating: false,
        error: error instanceof ApiError ? error.message : 'Failed to create task',
      }));
      
      captureException(error as Error, {
        api: {
          operation: 'createTask',
          data,
        },
      });
      
      transaction.setStatus('internal_error');
      throw error;
    } finally {
      transaction.finish();
    }
  }, []);
  
  // Update task
  const updateTask = useCallback(async (id: string, data: UpdateTaskDto) => {
    setState(prev => ({
      ...prev,
      updating: new Set(prev.updating).add(id),
      error: null,
    }));
    
    try {
      const updatedTask = await taskApi.update(id, data);

      setState(prev => ({
        ...prev,
        tasks: prev.tasks.map(task =>
          task.id === id ? updatedTask : task
        ),
        updating: new Set([...prev.updating].filter(i => i !== id)),
      }));
    } catch (error) {
      setState(prev => ({
        ...prev,
        updating: new Set([...prev.updating].filter(i => i !== id)),
        error: error instanceof ApiError ? error.message : 'Failed to update task',
      }));
      
      throw error;
    }
  }, []);

  // Delete task with optimistic update
  const deleteTask = useCallback(async (id: string) => {
    setState(prev => ({
      ...prev,
      deleting: new Set(prev.deleting).add(id),
      error: null,
    }));
    
    try {
      await taskApi.delete(id);
      
      setState(prev => ({
        ...prev,
        tasks: prev.tasks.filter(task => task.id !== id),
        total: prev.total - 1,
        deleting: new Set([...prev.deleting].filter(i => i !== id)),
      }));
    } catch (error) {
      setState(prev => ({
        ...prev,
        deleting: new Set([...prev.deleting].filter(i => i !== id)),
        error: error instanceof ApiError ? error.message : 'Failed to delete task',
      }));
      
      throw error;
    }
  }, []);

  // Toggle task completion
  const toggleTask = useCallback(async (id: string) => {
    const transaction = Sentry.startTransaction({
      name: 'task.toggle',
      op: 'user.action',
    });
    
    setState(prev => ({
      ...prev,
      updating: new Set(prev.updating).add(id),
    }));
    
    try {
      const updatedTask = await taskApi.toggleComplete(id);
      
      setState(prev => ({
        ...prev,
        tasks: prev.tasks.map(task => 
          task.id === id ? updatedTask : task
        ),
        updating: new Set([...prev.updating].filter(i => i !== id)),
      }));
      
      transaction.setStatus('ok');
    } catch (error) {
      setState(prev => ({
        ...prev,
        updating: new Set([...prev.updating].filter(i => i !== id)),
      }));
      
      transaction.setStatus('internal_error');
      throw error;
    } finally {
      transaction.finish();
    }
  }, []);
  
  // Batch update
  const batchUpdate = useCallback(async (ids: string[], completed: boolean) => {
    const transaction = Sentry.startTransaction({
      name: 'task.batch_update',
      op: 'user.action',
      data: { count: ids.length, completed },
    });
    
    setState(prev => ({
      ...prev,
      updating: new Set([...prev.updating, ...ids]),
    }));
    
    try {
      await taskApi.batchUpdate(ids, completed);
      
      setState(prev => ({
        ...prev,
        tasks: prev.tasks.map(task => 
          ids.includes(task.id) 
            ? { ...task, completed, completed_at: completed ? new Date().toISOString() : undefined }
            : task
        ),
        updating: new Set([...prev.updating].filter(id => !ids.includes(id))),
      }));
      
      transaction.setStatus('ok');
    } catch (error) {
      setState(prev => ({
        ...prev,
        updating: new Set([...prev.updating].filter(id => !ids.includes(id))),
      }));
      
      transaction.setStatus('internal_error');
      throw error;
    } finally {
      transaction.finish();
    }
  }, []);
  
  // Update filter
  const setFilter = useCallback((newFilter: Partial<TaskFilter>) => {
    setFilterState(prev => ({
      ...prev,
      ...newFilter,
      page: newFilter.search !== prev.search || 
             newFilter.completed !== prev.completed 
             ? 1 
             : newFilter.page || prev.page,
    }));
  }, []);
  
  // Fetch tasks on filter change
  useEffect(() => {
    fetchTasks();
    
    return () => {
      abortControllerRef.current?.abort();
    };
  }, [fetchTasks]);
  
  return {
    ...state,
    filter,
    fetchTasks,
    createTask,
    updateTask,
    deleteTask,
    toggleTask,
    batchUpdate,
    setFilter,
  };
}