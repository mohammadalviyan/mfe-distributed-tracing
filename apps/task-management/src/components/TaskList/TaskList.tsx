import React, { useState } from 'react';
import { Task } from '../../types/task';
import { TaskItem } from '../TaskItem/TaskItem';
import { measureComponentPerformance } from '../../utils/tracing';
import styles from './TaskList.module.css';

interface TaskListProps {
  tasks: Task[];
  updating: Set<string>;
  deleting: Set<string>;
  onToggle: (id: string) => Promise<void>;
  onUpdate: (id: string, title: string, description: string) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
  onBatchUpdate: (ids: string[], completed: boolean) => Promise<void>;
}

export const TaskList = measureComponentPerformance('TaskList')(
  React.memo<TaskListProps>(({
    tasks,
    updating,
    deleting,
    onToggle,
    onUpdate,
    onDelete,
    onBatchUpdate,
  }) => {
    const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set());
    const [editingId, setEditingId] = useState<string | null>(null);
    
    const handleSelectAll = () => {
      if (selectedIds.size === tasks.length) {
        setSelectedIds(new Set());
      } else {
        setSelectedIds(new Set(tasks.map(task => task.id)));
      }
    };
    
    const handleSelect = (id: string) => {
      const newSelected = new Set(selectedIds);
      if (newSelected.has(id)) {
        newSelected.delete(id);
      } else {
        newSelected.add(id);
      }
      setSelectedIds(newSelected);
    };
    
    const handleBatchComplete = async () => {
      if (selectedIds.size === 0) return;
      
      await onBatchUpdate(Array.from(selectedIds), true);
      setSelectedIds(new Set());
    };
    
    const handleBatchIncomplete = async () => {
      if (selectedIds.size === 0) return;
      
      await onBatchUpdate(Array.from(selectedIds), false);
      setSelectedIds(new Set());
    };
    
    if (tasks.length === 0) {
      return (
        <div className={styles.empty}>
          <p>No tasks yet. Create your first one!</p>
        </div>
      );
    }
    
    return (
      <div className={styles.container}>
        {selectedIds.size > 0 && (
          <div className={styles.batchActions}>
            <span>{selectedIds.size} selected</span>
            <button onClick={handleBatchComplete} className={styles.batchButton}>
              Mark Complete
            </button>
            <button onClick={handleBatchIncomplete} className={styles.batchButton}>
              Mark Incomplete
            </button>
            <button onClick={() => setSelectedIds(new Set())} className={styles.cancelButton}>
              Cancel
            </button>
          </div>
        )}
        
        <div className={styles.header}>
          <input
            type="checkbox"
            checked={selectedIds.size === tasks.length && tasks.length > 0}
            onChange={handleSelectAll}
            className={styles.selectAll}
          />
          <span className={styles.selectAllLabel}>Select All</span>
        </div>
        
        <ul className={styles.list}>
          {tasks.map(task => (
            <TaskItem
              key={task.id}
              task={task}
              isUpdating={updating.has(task.id)}
              isDeleting={deleting.has(task.id)}
              isSelected={selectedIds.has(task.id)}
              isEditing={editingId === task.id}
              onToggle={onToggle}
              onUpdate={onUpdate}
              onDelete={onDelete}
              onSelect={handleSelect}
              onEdit={() => setEditingId(task.id)}
              onCancelEdit={() => setEditingId(null)}
            />
          ))}
        </ul>
      </div>
    );
  })
);