package usecase

import (
	"context"
	"fmt"
	"time"

	"mfe-app/services/task-service/internal/domain"

	"github.com/getsentry/sentry-go"
	"github.com/google/uuid"
)

type taskUseCase struct {
	taskRepo domain.TaskRepository
}

// NewTaskUseCase creates a new task use case
func NewTaskUseCase(taskRepo domain.TaskRepository) TaskUseCase {
	return &taskUseCase{
		taskRepo: taskRepo,
	}
}

// Create creates a new task
func (uc *taskUseCase) Create(ctx context.Context, title, description string) (*domain.Task, error) {
	span := sentry.StartSpan(ctx, "task.create")
	span.Description = "Create new task"
	span.Op = "usecase.task.create"
	span.SetData("task.title", title)
	defer span.Finish()

	task := &domain.Task{
		Title:       title,
		Description: description,
	}

	// Validate
	if err := task.Validate(); err != nil {
		span.Status = sentry.SpanStatusInvalidArgument
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Create
	if err := uc.taskRepo.Create(span.Context(), task); err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, err
	}

	span.Status = sentry.SpanStatusOK
	span.SetData("task.id", task.ID.String())
	return task, nil
}

// GetByID retrieves a task by ID
func (uc *taskUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	span := sentry.StartSpan(ctx, "task.get_by_id")
	span.Description = "Get task by ID"
	span.Op = "usecase.task.get_by_id"
	span.SetData("task.id", id.String())
	defer span.Finish()

	task, err := uc.taskRepo.GetByID(span.Context(), id)
	if err != nil {
		span.Status = sentry.SpanStatusNotFound
		return nil, err
	}

	span.Status = sentry.SpanStatusOK
	span.SetData("task.title", task.Title)
	return task, nil
}

// GetAll retrieves all tasks with filtering
func (uc *taskUseCase) GetAll(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int, error) {
	span := sentry.StartSpan(ctx, "task.get_all")
	span.Description = "Get all tasks with filtering"
	span.Op = "usecase.task.get_all"
	defer span.Finish()

	span.SetData("filter.search", filter.Search)
	span.SetData("filter.page", fmt.Sprintf("%d", filter.Page))
	span.SetData("filter.per_page", fmt.Sprintf("%d", filter.PerPage))
	if filter.Completed != nil {
		span.SetData("filter.completed", fmt.Sprintf("%t", *filter.Completed))
	}

	tasks, total, err := uc.taskRepo.GetAll(span.Context(), filter)
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, 0, err
	}

	span.SetData("result.count", fmt.Sprintf("%d", len(tasks)))
	span.SetData("result.total", fmt.Sprintf("%d", total))
	span.Status = sentry.SpanStatusOK

	return tasks, total, nil
}

// Update updates a task
func (uc *taskUseCase) Update(ctx context.Context, id uuid.UUID, title, description string) (*domain.Task, error) {
	span := sentry.StartSpan(ctx, "task.update")
	span.Description = "Update task"
	span.Op = "usecase.task.update"
	span.SetData("task.id", id.String())
	span.SetData("task.title", title)
	defer span.Finish()

	// Get existing task
	task, err := uc.taskRepo.GetByID(span.Context(), id)
	if err != nil {
		span.Status = sentry.SpanStatusNotFound
		return nil, err
	}

	// Update fields
	task.Title = title
	task.Description = description

	// Validate
	if err := task.Validate(); err != nil {
		span.Status = sentry.SpanStatusInvalidArgument
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Save
	if err := uc.taskRepo.Update(span.Context(), task); err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, err
	}

	span.Status = sentry.SpanStatusOK
	return task, nil
}

// Delete deletes a task
func (uc *taskUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	span := sentry.StartSpan(ctx, "task.delete")
	span.Description = "Delete task"
	span.Op = "usecase.task.delete"
	span.SetData("task.id", id.String())
	defer span.Finish()

	err := uc.taskRepo.Delete(span.Context(), id)
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return err
	}

	span.Status = sentry.SpanStatusOK
	return nil
}

// ToggleComplete toggles task completion status
func (uc *taskUseCase) ToggleComplete(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	span := sentry.StartSpan(ctx, "task.toggle_complete")
	span.Description = "Toggle task completion status"
	span.Op = "usecase.task.toggle_complete"
	span.SetData("task.id", id.String())
	defer span.Finish()

	// Get task
	task, err := uc.taskRepo.GetByID(span.Context(), id)
	if err != nil {
		span.Status = sentry.SpanStatusNotFound
		return nil, err
	}

	// Toggle
	task.ToggleComplete()
	span.SetData("completed", fmt.Sprintf("%t", task.Completed))

	// Save
	if err := uc.taskRepo.Update(span.Context(), task); err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, err
	}

	span.Status = sentry.SpanStatusOK
	return task, nil
}

// BatchComplete marks multiple tasks as complete/incomplete
func (uc *taskUseCase) BatchComplete(ctx context.Context, ids []uuid.UUID, completed bool) error {
	span := sentry.StartSpan(ctx, "task.batch_complete")
	span.Description = "Batch update task completion status"
	span.Op = "usecase.task.batch_complete"
	defer span.Finish()

	span.SetData("ids.count", fmt.Sprintf("%d", len(ids)))
	span.SetData("completed", fmt.Sprintf("%t", completed))

	updates := map[string]interface{}{
		"completed": completed,
	}

	if completed {
		updates["completed_at"] = time.Now()
	} else {
		updates["completed_at"] = nil
	}

	err := uc.taskRepo.BatchUpdate(span.Context(), ids, updates)
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return err
	}

	span.Status = sentry.SpanStatusOK
	return nil
}

// GetStats retrieves task statistics
func (uc *taskUseCase) GetStats(ctx context.Context) (*domain.TaskStats, error) {
	span := sentry.StartSpan(ctx, "task.get_stats")
	span.Description = "Get task statistics"
	span.Op = "usecase.task.get_stats"
	defer span.Finish()

	stats, err := uc.taskRepo.GetStats(span.Context())
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return nil, err
	}

	span.SetData("stats.total", fmt.Sprintf("%d", stats.Total))
	span.SetData("stats.completed", fmt.Sprintf("%d", stats.Completed))
	span.SetData("stats.incomplete", fmt.Sprintf("%d", stats.Incomplete))
	span.Status = sentry.SpanStatusOK

	return stats, nil
}
