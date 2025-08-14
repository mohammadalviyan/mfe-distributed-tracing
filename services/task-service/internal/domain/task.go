package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Task represents a task item
type Task struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// Validate validates task fields
func (t *Task) Validate() error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	if len(t.Title) > 255 {
		return errors.New("title must be less than 255 characters")
	}
	if len(t.Description) > 1000 {
		return errors.New("description must be less than 1000 characters")
	}
	return nil
}

// ToggleComplete toggles the completion status
func (t *Task) ToggleComplete() {
	t.Completed = !t.Completed
	t.UpdatedAt = time.Now()

	if t.Completed {
		now := time.Now()
		t.CompletedAt = &now
	} else {
		t.CompletedAt = nil
	}
}
