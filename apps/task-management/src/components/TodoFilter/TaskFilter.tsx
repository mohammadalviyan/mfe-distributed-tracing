import React, { useState, useEffect } from 'react';
import { TaskFilter as TaskFilterType } from '../../types/task';
import { useDebounce } from '../../hooks/useDebounce';
import { useInteractionTracking } from '../../utils/tracing';
import styles from './TaskFilter.module.css';

interface TaskFilterProps {
  filter: TaskFilterType;
  onFilterChange: (filter: Partial<TaskFilterType>) => void;
  total: number;
  loading: boolean;
}

export const TaskFilter: React.FC<TaskFilterProps> = ({
  filter,
  onFilterChange,
  total,
  loading,
}) => {
  const [searchInput, setSearchInput] = useState(filter.search || '');
  const debouncedSearch = useDebounce(searchInput, 300);
  const trackInteraction = useInteractionTracking('task.filter');

  useEffect(() => {
    if (debouncedSearch !== filter.search) {
      trackInteraction({ filterType: 'search', value: debouncedSearch });
      onFilterChange({ search: debouncedSearch });
    }
  }, [debouncedSearch, filter.search, onFilterChange, trackInteraction]);
  
  const handleCompletedChange = (value: string) => {
    trackInteraction({ filterType: 'completed', value });
    
    if (value === 'all') {
      onFilterChange({ completed: undefined });
    } else {
      onFilterChange({ completed: value === 'completed' });
    }
  };
  
  const currentPage = filter.page || 1;
  const perPage = filter.perPage || 20;
  const totalPages = Math.ceil(total / perPage);
  
  return (
    <div className={styles.container}>
      <div className={styles.filters}>
        <div className={styles.searchContainer}>
          <input
            type="text"
            value={searchInput}
            onChange={(e) => setSearchInput(e.target.value)}
            placeholder="Search tasks..."
            className={styles.searchInput}
            disabled={loading}
          />
          {searchInput && (
            <button
              onClick={() => setSearchInput('')}
              className={styles.clearButton}
              aria-label="Clear search"
            >
              ✕
            </button>
          )}
        </div>
        
        <select
          value={filter.completed === undefined ? 'all' : filter.completed ? 'completed' : 'incomplete'}
          onChange={(e) => handleCompletedChange(e.target.value)}
          className={styles.select}
          disabled={loading}
        >
          <option value="all">All Tasks</option>
          <option value="completed">Completed</option>
          <option value="incomplete">Incomplete</option>
        </select>
      </div>
      
      {totalPages > 1 && (
        <div className={styles.pagination}>
          <button
            onClick={() => onFilterChange({ page: currentPage - 1 })}
            disabled={currentPage === 1 || loading}
            className={styles.pageButton}
          >
            Previous
          </button>
          
          <span className={styles.pageInfo}>
            Page {currentPage} of {totalPages}
          </span>
          
          <button
            onClick={() => onFilterChange({ page: currentPage + 1 })}
            disabled={currentPage === totalPages || loading}
            className={styles.pageButton}
          >
            Next
          </button>
        </div>
      )}
      
      <div className={styles.results}>
        {loading ? 'Loading...' : `${total} tasks found`}
      </div>
    </div>
  );
};