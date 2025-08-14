import React, { useState } from 'react';
import * as Sentry from '@sentry/react';
import { CreateTaskDto } from '../../types/task';
import styles from './TaskForm.module.css';

interface TaskFormProps {
  onSubmit: (data: CreateTaskDto) => Promise<void>;
  isCreating: boolean;
}

export const TaskForm: React.FC<TaskFormProps> = ({ onSubmit, isCreating }) => {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [error, setError] = useState<string | null>(null);
  
  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    
    if (title.trim() === '') {
      setError('Title is required');
      return;
    }
    
    if (title.length > 255) {
      setError('Title must be less than 255 characters');
      return;
    }
    
    if (description.length > 1000) {
      setError('Description must be less than 1000 characters');
      return;
    }
    
    const transaction = Sentry.startTransaction({
      name: 'task.create',
      op: 'user.submit',
    });
    
    try {
      await onSubmit({
        title: title.trim(),
        description: description.trim() || undefined,
      });
      
      // Clear form on success
      setTitle('');
      setDescription('');
      
      transaction.setStatus('ok');
    } catch (error) {
      setError('Failed to create task');
      transaction.setStatus('internal_error');
    } finally {
      transaction.finish();
    }
  };
  
  return (
    <form onSubmit={handleSubmit} className={styles.form}>
      <h2 className={styles.title}>Create New Task</h2>

      {error && (
        <div className={styles.error}>{error}</div>
      )}
      
      <div className={styles.field}>
        <input
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="What needs to be done?"
          className={styles.input}
          disabled={isCreating}
          maxLength={255}
        />
        <span className={styles.charCount}>{title.length}/255</span>
      </div>
      
      <div className={styles.field}>
        <textarea
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="Add a description (optional)"
          className={styles.textarea}
          disabled={isCreating}
          rows={3}
          maxLength={1000}
        />
        <span className={styles.charCount}>{description.length}/1000</span>
      </div>
      
      <button
        type="submit"
        disabled={isCreating || title.trim() === ''}
        className={styles.submitButton}
      >
        {isCreating ? 'Creating...' : 'Add Task'}
      </button>
    </form>
  );
};