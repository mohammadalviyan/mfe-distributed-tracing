import React, { useEffect, useState } from 'react';
import { TaskStats as TaskStatsType } from '../../types/task';
import { taskApi } from '../../services/api';
import { startSpan } from '../../utils/tracing';
import styles from './TaskStats.module.css';

export const TaskStats: React.FC = () => {
  const [stats, setStats] = useState<TaskStatsType | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  
  useEffect(() => {
    const fetchStats = async () => {
      startSpan('task.stats', 'Fetch task statistics', async (span) => {
        try {
          const data = await taskApi.getStats();
          setStats(data);
          span?.setData('stats', data);
        } catch (err) {
          setError('Failed to load statistics');
          span?.setStatus('internal_error');
        } finally {
          setLoading(false);
        }
      });
    };
    
    fetchStats();
    
    // Refresh stats every 30 seconds
    const interval = setInterval(fetchStats, 30000);
    return () => clearInterval(interval);
  }, []);
  
  if (loading) {
    return <div className={styles.container}>Loading statistics...</div>;
  }
  
  if (error || !stats) {
    return <div className={styles.container}>{error || 'No statistics available'}</div>;
  }
  
  const completionRate = stats.total > 0 
    ? Math.round((stats.completed / stats.total) * 100) 
    : 0;
  
  return (
    <div className={styles.container}>
      <h3 className={styles.title}>Statistics</h3>
      
      <div className={styles.stats}>
        <div className={styles.stat}>
          <span className={styles.label}>Total</span>
          <span className={styles.value}>{stats.total}</span>
        </div>
        
        <div className={styles.stat}>
          <span className={styles.label}>Completed</span>
          <span className={styles.value}>{stats.completed}</span>
        </div>
        
        <div className={styles.stat}>
          <span className={styles.label}>Incomplete</span>
          <span className={styles.value}>{stats.incomplete}</span>
        </div>
        
        <div className={styles.stat}>
          <span className={styles.label}>Completion Rate</span>
          <span className={styles.value}>{completionRate}%</span>
        </div>
      </div>
      
      <div className={styles.progressBar}>
        <div 
          className={styles.progressFill} 
          style={{ width: `${completionRate}%` }}
        />
      </div>
    </div>
  );
};