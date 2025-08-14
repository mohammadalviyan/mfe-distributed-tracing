package domain

import (
	"context"

	"github.com/google/uuid"
)

// TaskRepository defines the interface for task storage
type TaskRepository interface {
	Create(ctx context.Context, task *Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*Task, error)
	GetAll(ctx context.Context, filter TaskFilter) ([]*Task, int, error)
	Update(ctx context.Context, task *Task) error
	Delete(ctx context.Context, id uuid.UUID) error
	BatchUpdate(ctx context.Context, ids []uuid.UUID, updates map[string]interface{}) error
	GetStats(ctx context.Context) (*TaskStats, error)
}

// TaskFilter represents filtering options
type TaskFilter struct {
	Search    string
	Completed *bool
	Page      int
	PerPage   int
}

// TaskStats represents task statistics
type TaskStats struct {
	Total      int `json:"total"`
	Completed  int `json:"completed"`
	Incomplete int `json:"incomplete"`
}
