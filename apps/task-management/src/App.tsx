import { useEffect } from 'react';
import * as Sentry from '@sentry/react';
import { TaskList } from './components/TaskList/TaskList';
import { TaskForm } from './components/TaskForm/TaskForm';
import { TaskFilter } from './components/TodoFilter/TaskFilter';
import { TaskStats } from './components/TaskStats/TaskStats';
import { ErrorBoundary } from './components/ErrorBoundary/ErrorBoundary';
import { useTasks } from './hooks/useTasks';
import { useSentryUser } from './hooks/useSentry';
import './App.css';

// Wrap App with Sentry profiler
const App = Sentry.withProfiler(() => {
  const {
    tasks,
    total,
    loading,
    error,
    creating,
    updating,
    deleting,
    filter,
    createTask,
    updateTask,
    deleteTask,
    toggleTask,
    batchUpdate,
    setFilter,
  } = useTasks();

  // Set user context (in a real app, this would come from auth)
  useSentryUser('demo-user', 'demo@example.com');
  
  // Wrapper function to match TaskList expected signature
  const handleUpdateTask = async (id: string, title: string, description: string) => {
    await updateTask(id, { title, description });
  };
  
  // Track page views
  useEffect(() => {
    const transaction = Sentry.startTransaction({
      name: 'task.page_view',
      op: 'navigation',
    });
    
    Sentry.getCurrentHub().configureScope((scope) => {
      scope.setSpan(transaction);
    });
    
    return () => {
      transaction.finish();
    };
  }, []);
  
  return (
    <div className="app">
      <header className="header">
        <h1>Task App with Distributed Tracing</h1>
        <p className="subtitle">
          Powered by Sentry • Trace ID: {Sentry.getCurrentHub().getScope()?.getTransaction()?.traceId}
        </p>
      </header>
      
      <main className="main">
        <div className="container">
          <ErrorBoundary>
            <div className="sidebar">
              <TaskForm onSubmit={createTask} isCreating={creating} />
              <TaskStats />
            </div>
            
            <div className="content">
              {error && (
                <div className="error-banner">
                  <span>{error}</span>
                  <button 
                    onClick={() => window.location.reload()} 
                    className="error-button"
                  >
                    Retry
                  </button>
                </div>
              )}
              
              <TaskFilter
                filter={filter}
                onFilterChange={setFilter}
                total={total}
                loading={loading}
              />
              
              <TaskList
                tasks={tasks}
                updating={updating}
                deleting={deleting}
                onToggle={toggleTask}
                onUpdate={handleUpdateTask}
                onDelete={deleteTask}
                onBatchUpdate={batchUpdate}
              />
            </div>
          </ErrorBoundary>
        </div>
      </main>
      
      <footer className="footer">
        <p>
          View traces in your{' '}
          <a 
            href="https://sentry.io/performance/" 
            target="_blank" 
            rel="noopener noreferrer"
          >
            Sentry Dashboard
          </a>
        </p>
      </footer>
    </div>
  );
});

export default App;