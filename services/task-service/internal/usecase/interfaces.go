package usecase

import (
	"context"

	"mfe-app/services/task-service/internal/domain"

	"github.com/google/uuid"
)

// TaskUseCase defines the interface for task business logic
type TaskUseCase interface {
	Create(ctx context.Context, title, description string) (*domain.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	GetAll(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int, error)
	Update(ctx context.Context, id uuid.UUID, title, description string) (*domain.Task, error)
	Delete(ctx context.Context, id uuid.UUID) error
	ToggleComplete(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	BatchComplete(ctx context.Context, ids []uuid.UUID, completed bool) error
	GetStats(ctx context.Context) (*domain.TaskStats, error)
}
