export interface Task {
  id: string;
  title: string;
  description: string;
  completed: boolean;
  created_at: string;
  updated_at: string;
  completed_at?: string;
}

export interface CreateTaskDto {
  title: string;
  description?: string;
}

export interface UpdateTaskDto {
  title: string;
  description?: string;
}

export interface TaskFilter {
  search?: string;
  completed?: boolean;
  page?: number;
  perPage?: number;
}

export interface TaskStats {
  total: number;
  completed: number;
  incomplete: number;
}

export interface ListResponse<T> {
  data: T[];
  meta: {
    total: number;
    page: number;
    per_page: number;
    trace_id?: string;
  };
}

export type TaskSortBy = 'created_at' | 'title' | 'completed';
export type TaskSortOrder = 'asc' | 'desc';