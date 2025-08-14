import React, { useState } from 'react';
import * as Sentry from '@sentry/react';
import { Task } from '../../types/task';
import styles from './TaskItem.module.css';

interface TaskItemProps {
  task: Task;
  isUpdating: boolean;
  isDeleting: boolean;
  isSelected: boolean;
  isEditing: boolean;
  onToggle: (id: string) => Promise<void>;
  onUpdate: (id: string, title: string, description: string) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
  onSelect: (id: string) => void;
  onEdit: () => void;
  onCancelEdit: () => void;
}

export const TaskItem: React.FC<TaskItemProps> = ({
  task,
  isUpdating,
  isDeleting,
  isSelected,
  isEditing,
  onToggle,
  onUpdate,
  onDelete,
  onSelect,
  onEdit,
  onCancelEdit,
}) => {
  const [editTitle, setEditTitle] = useState(task.title);
  const [editDescription, setEditDescription] = useState(task.description);

  const handleToggle = async () => {
    const transaction = Sentry.startTransaction({
      name: 'task.toggle',
      op: 'user.click',
      data: { taskId: task.id },
    });
    
    try {
      await onToggle(task.id);
      transaction.setStatus('ok');
    } catch (error) {
      transaction.setStatus('internal_error');
    } finally {
      transaction.finish();
    }
  };
  
  const handleSave = async () => {
    if (editTitle.trim() === '') return;

    await onUpdate(task.id, editTitle, editDescription);
    onCancelEdit();
  };
  
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSave();
    } else if (e.key === 'Escape') {
      onCancelEdit();
    }
  };
  
  const isDisabled = isUpdating || isDeleting;
  
  if (isEditing) {
    return (
      <li className={styles.item}>
        <div className={styles.editForm}>
          <input
            type="text"
            value={editTitle}
            onChange={(e) => setEditTitle(e.target.value)}
            onKeyDown={handleKeyDown}
            className={styles.editInput}
            placeholder="Task title"
            autoFocus
          />
          <textarea
            value={editDescription}
            onChange={(e) => setEditDescription(e.target.value)}
            onKeyDown={handleKeyDown}
            className={styles.editTextarea}
            placeholder="Description (optional)"
            rows={2}
          />
          <div className={styles.editActions}>
            <button 
              onClick={handleSave} 
              disabled={editTitle.trim() === ''}
              className={styles.saveButton}
            >
              Save
            </button>
            <button onClick={onCancelEdit} className={styles.cancelButton}>
              Cancel
            </button>
          </div>
        </div>
      </li>
    );
  }
  
  return (
    <li className={`${styles.item} ${task.completed ? styles.completed : ''} ${isDeleting ? styles.deleting : ''}`}>
      <div className={styles.content}>
        <input
          type="checkbox"
          checked={isSelected}
          onChange={() => onSelect(task.id)}
          className={styles.selectCheckbox}
          disabled={isDisabled}
        />
        
        <input
          type="checkbox"
          checked={task.completed}
          onChange={handleToggle}
          disabled={isDisabled}
          className={styles.checkbox}
        />
        
        <div className={styles.text}>
          <h3 className={styles.title}>{task.title}</h3>
          {task.description && (
            <p className={styles.description}>{task.description}</p>
          )}
          <div className={styles.meta}>
            <span className={styles.date}>
              Created: {new Date(task.created_at).toLocaleDateString()}
            </span>
            {task.completed_at && (
              <span className={styles.date}>
                Completed: {new Date(task.completed_at).toLocaleDateString()}
              </span>
            )}
          </div>
        </div>
        
        <div className={styles.actions}>
          <button
            onClick={onEdit}
            disabled={isDisabled}
            className={styles.editButton}
            aria-label="Edit task"
          >
            ✏️
          </button>
          <button
            onClick={() => onDelete(task.id)}
            disabled={isDisabled}
            className={styles.deleteButton}
            aria-label="Delete task"
          >
            🗑️
          </button>
        </div>
      </div>
      
      {isUpdating && (
        <div className={styles.loadingOverlay}>
          <span>Updating...</span>
        </div>
      )}
    </li>
  );
};