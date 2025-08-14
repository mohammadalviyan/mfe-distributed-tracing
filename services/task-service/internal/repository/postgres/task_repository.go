package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"mfe-app/services/task-service/internal/domain"
	"mfe-app/services/task-service/internal/infrastructure/database"

	"github.com/google/uuid"
)

// TaskRepository implements domain.TaskRepository
type TaskRepository struct {
	db *sql.DB
}

// NewTaskRepository creates a new task repository
func NewTaskRepository(db *sql.DB) domain.TaskRepository {
	return &TaskRepository{db: db}
}

// Create creates a new task
func (r *TaskRepository) Create(ctx context.Context, task *domain.Task) error {
	query := `
		INSERT INTO tasks (title, description)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at
	`

	row := database.TracedQueryRow(
		ctx, r.db, "task.create",
		query, task.Title, task.Description,
	)

	err := row.Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	task.Completed = false
	return nil
}

// GetByID retrieves a task by ID
func (r *TaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	query := `
		SELECT id, title, description, completed, created_at, updated_at, completed_at
		FROM tasks
		WHERE id = $1
	`

	row := database.TracedQueryRow(ctx, r.db, "task.get_by_id", query, id)

	task := &domain.Task{}
	err := row.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
		&task.UpdatedAt,
		&task.CompletedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("task not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// GetAll retrieves tasks with filtering and pagination
func (r *TaskRepository) GetAll(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int, error) {
	// Build query
	var conditions []string
	var args []interface{}
	argCount := 0

	// Base query for counting
	countQuery := "SELECT COUNT(*) FROM tasks"

	// Add filters
	if filter.Search != "" {
		argCount++
		conditions = append(conditions, fmt.Sprintf(
			"(title ILIKE $%d OR description ILIKE $%d)",
			argCount, argCount,
		))
		searchPattern := "%" + filter.Search + "%"
		args = append(args, searchPattern)
	}

	if filter.Completed != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("completed = $%d", argCount))
		args = append(args, *filter.Completed)
	}

	// Add WHERE clause if conditions exist
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	var total int
	row := database.TracedQueryRow(ctx, r.db, "task.count", countQuery+whereClause, args...)
	if err := row.Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count tasks: %w", err)
	}

	// Build main query
	query := `
		SELECT id, title, description, completed, created_at, updated_at, completed_at
		FROM tasks
	` + whereClause + `
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`

	// Add pagination args
	if filter.PerPage <= 0 {
		filter.PerPage = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	offset := (filter.Page - 1) * filter.PerPage
	args = append(args, filter.PerPage, offset)

	// Format query with correct arg numbers
	query = fmt.Sprintf(query, argCount+1, argCount+2)

	// Execute query
	rows, err := database.TracedQuery(ctx, r.db, "task.get_all", query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get tasks: %w", err)
	}
	defer rows.Close()

	// Scan results
	var tasks []*domain.Task
	for rows.Next() {
		task := &domain.Task{}
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.CompletedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan task: %w", err)
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate tasks: %w", err)
	}

	return tasks, total, nil
}

// Update updates a task
func (r *TaskRepository) Update(ctx context.Context, task *domain.Task) error {
	query := `
		UPDATE tasks
		SET title = $1, description = $2, completed = $3, completed_at = $4
		WHERE id = $5
		RETURNING updated_at
	`

	row := database.TracedQueryRow(
		ctx, r.db, "task.update",
		query, task.Title, task.Description, task.Completed, task.CompletedAt, task.ID,
	)

	err := row.Scan(&task.UpdatedAt)
	if err == sql.ErrNoRows {
		return fmt.Errorf("task not found")
	}
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

// Delete deletes a task
func (r *TaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := "DELETE FROM tasks WHERE id = $1"

	result, err := database.TracedExec(ctx, r.db, "task.delete", query, id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// BatchUpdate updates multiple tasks
func (r *TaskRepository) BatchUpdate(ctx context.Context, ids []uuid.UUID, updates map[string]interface{}) error {
	if len(ids) == 0 {
		return nil
	}

	// Build SET clause
	var setClauses []string
	var args []interface{}
	argCount := 0

	for field, value := range updates {
		argCount++
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", field, argCount))
		args = append(args, value)
	}

	if len(setClauses) == 0 {
		return fmt.Errorf("no updates provided")
	}

	// Build IN clause for IDs
	var idPlaceholders []string
	for _, id := range ids {
		argCount++
		idPlaceholders = append(idPlaceholders, fmt.Sprintf("$%d", argCount))
		args = append(args, id)
	}

	query := fmt.Sprintf(
		"UPDATE tasks SET %s WHERE id IN (%s)",
		strings.Join(setClauses, ", "),
		strings.Join(idPlaceholders, ", "),
	)

	result, err := database.TracedExec(ctx, r.db, "task.batch_update", query, args...)
	if err != nil {
		return fmt.Errorf("failed to batch update: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected != int64(len(ids)) {
		return fmt.Errorf("some tasks not found")
	}

	return nil
}

// GetStats retrieves task statistics
func (r *TaskRepository) GetStats(ctx context.Context) (*domain.TaskStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE completed = true) as completed,
			COUNT(*) FILTER (WHERE completed = false) as incomplete
		FROM tasks
	`

	row := database.TracedQueryRow(ctx, r.db, "task.stats", query)

	stats := &domain.TaskStats{}
	err := row.Scan(&stats.Total, &stats.Completed, &stats.Incomplete)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return stats, nil
}
