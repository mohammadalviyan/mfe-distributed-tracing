package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"mfe-app/services/task-service/internal/domain"
	"mfe-app/services/task-service/internal/usecase"

	"github.com/getsentry/sentry-go"
	"github.com/google/uuid"
)

// TaskHandler handles task-related HTTP requests
type TaskHandler struct {
	taskUseCase usecase.TaskUseCase
}

// NewTaskHandler creates a new task handler
func NewTaskHandler(taskUseCase usecase.TaskUseCase) *TaskHandler {
	return &TaskHandler{
		taskUseCase: taskUseCase,
	}
}

// CreateTaskRequest represents a request to create a task
type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// UpdateTaskRequest represents a request to update a task
type UpdateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// BatchOperationRequest represents a batch operation request
type BatchOperationRequest struct {
	IDs       []uuid.UUID `json:"ids"`
	Completed bool        `json:"completed"`
}

// ListResponse represents a paginated list response
type ListResponse struct {
	Data []*domain.Task `json:"data"`
	Meta Meta           `json:"meta"`
}

// Meta represents response metadata
type Meta struct {
	Total   int    `json:"total"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
	TraceID string `json:"trace_id,omitempty"`
}

// Create handles POST /api/tasks
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.taskUseCase.Create(ctx, req.Title, req.Description)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	h.respondJSON(w, r, http.StatusCreated, task)
}

// GetByID handles GET /api/tasks/:id
func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr, err := h.extractIDFromPath(r.URL.Path)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	task, err := h.taskUseCase.GetByID(ctx, id)
	if err != nil {
		h.respondError(w, r, http.StatusNotFound, "Task not found")
		return
	}

	h.respondJSON(w, r, http.StatusOK, task)
}

// GetAll handles GET /api/tasks
func (h *TaskHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	filter := domain.TaskFilter{
		Search:  r.URL.Query().Get("search"),
		Page:    h.parseInt(r.URL.Query().Get("page"), 1),
		PerPage: h.parseInt(r.URL.Query().Get("per_page"), 20),
	}

	// Parse completed filter
	if completedStr := r.URL.Query().Get("completed"); completedStr != "" {
		completed := completedStr == "true"
		filter.Completed = &completed
	}

	tasks, total, err := h.taskUseCase.GetAll(ctx, filter)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, "Failed to get tasks")
		return
	}

	// Get trace ID
	var traceID string
	if span := sentry.SpanFromContext(ctx); span != nil {
		traceID = span.TraceID.String()
	}

	response := ListResponse{
		Data: tasks,
		Meta: Meta{
			Total:   total,
			Page:    filter.Page,
			PerPage: filter.PerPage,
			TraceID: traceID,
		},
	}

	h.respondJSON(w, r, http.StatusOK, response)
}

// Update handles PUT /api/tasks/:id
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr, err := h.extractIDFromPath(r.URL.Path)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.taskUseCase.Update(ctx, id, req.Title, req.Description)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	h.respondJSON(w, r, http.StatusOK, task)
}

// Delete handles DELETE /api/tasks/:id
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr, err := h.extractIDFromPath(r.URL.Path)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.taskUseCase.Delete(ctx, id); err != nil {
		h.respondError(w, r, http.StatusNotFound, "Task not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ToggleComplete handles PATCH /api/tasks/:id/toggle
func (h *TaskHandler) ToggleComplete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	idStr, err := h.extractIDFromPath(r.URL.Path)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	// Remove /toggle suffix if present
	if strings.HasSuffix(idStr, "/toggle") {
		idStr = strings.TrimSuffix(idStr, "/toggle")
	}

	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid ID format")
		return
	}

	task, err := h.taskUseCase.ToggleComplete(ctx, id)
	if err != nil {
		h.respondError(w, r, http.StatusNotFound, "Task not found")
		return
	}

	h.respondJSON(w, r, http.StatusOK, task)
}

// BatchOperation handles POST /api/tasks/batch
func (h *TaskHandler) BatchOperation(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req BatchOperationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, r, http.StatusBadRequest, "Invalid request body")
		return
	}

	if len(req.IDs) == 0 {
		h.respondError(w, r, http.StatusBadRequest, "No IDs provided")
		return
	}

	if err := h.taskUseCase.BatchComplete(ctx, req.IDs, req.Completed); err != nil {
		h.respondError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	h.respondJSON(w, r, http.StatusOK, map[string]interface{}{
		"updated": len(req.IDs),
	})
}

// GetStats handles GET /api/tasks/stats
func (h *TaskHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	stats, err := h.taskUseCase.GetStats(ctx)
	if err != nil {
		h.respondError(w, r, http.StatusInternalServerError, "Failed to get stats")
		return
	}

	h.respondJSON(w, r, http.StatusOK, stats)
}

// Health handles GET /api/health
func (h *TaskHandler) Health(w http.ResponseWriter, r *http.Request) {
	h.respondJSON(w, r, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// TestError handles GET /api/test-error (for development only)
func (h *TaskHandler) TestError(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Test different types of errors
	errorType := r.URL.Query().Get("type")

	switch errorType {
	case "panic":
		panic("Test panic for Sentry")
	case "exception":
		err := fmt.Errorf("test exception from handler")
		sentry.CaptureException(err)
		h.respondError(w, r, http.StatusInternalServerError, "Test exception sent to Sentry")
	case "context":
		err := fmt.Errorf("test error with context")
		if span := sentry.SpanFromContext(ctx); span != nil {
			span.SetData("test.error", err.Error())
		}
		sentry.CaptureException(err)
		h.respondError(w, r, http.StatusInternalServerError, "Test error with context sent to Sentry")
	default:
		// Simple message
		sentry.CaptureMessage("Test message from task handler")
		h.respondJSON(w, r, http.StatusOK, map[string]string{
			"message": "Test message sent to Sentry",
		})
	}
}

// Helper methods

func (h *TaskHandler) respondJSON(w http.ResponseWriter, r *http.Request, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// Log error but don't try to write again
		if span := sentry.SpanFromContext(r.Context()); span != nil {
			sentry.CaptureException(err)
		}
	}
}

func (h *TaskHandler) respondError(w http.ResponseWriter, r *http.Request, status int, message string) {
	h.respondJSON(w, r, status, map[string]string{
		"error": message,
	})
}

func (h *TaskHandler) parseInt(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return value
}

// extractIDFromPath extracts the ID from URL path like /api/tasks/{id}
func (h *TaskHandler) extractIDFromPath(path string) (string, error) {
	// Remove /api/tasks/ prefix
	parts := strings.Split(strings.TrimPrefix(path, "/api/tasks/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return "", fmt.Errorf("no ID found in path")
	}
	return parts[0], nil
}

// HandleTaskWithID handles requests to /api/tasks/{id} and /api/tasks/{id}/toggle
func (h *TaskHandler) HandleTaskWithID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Check if it's a toggle request
	if strings.HasSuffix(path, "/toggle") {
		if r.Method == "PATCH" {
			h.ToggleComplete(w, r)
			return
		}
	}

	// Handle regular task by ID operations
	switch r.Method {
	case "GET":
		h.GetByID(w, r)
	case "PUT":
		h.Update(w, r)
	case "DELETE":
		h.Delete(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
