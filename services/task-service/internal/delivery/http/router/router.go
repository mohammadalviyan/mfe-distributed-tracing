package router

import (
	"net/http"

	"mfe-app/services/task-service/internal/delivery/http/handler"

	"mfe-app/services/task-service/internal/delivery/http/middleware"
)

// NewRouter creates a new HTTP router
func NewRouter(taskHandler *handler.TaskHandler, middlewareStack middleware.MiddlewareFunc) http.Handler {
	mux := http.NewServeMux()

	// Health check (no middleware)
	mux.HandleFunc("/api/health", taskHandler.Health)

	// Test error endpoint (development only)
	mux.HandleFunc("/api/test-error", wrap(middlewareStack, taskHandler.TestError))

	// Task routes with middleware - specific routes first
	mux.HandleFunc("/api/tasks/stats", wrap(middlewareStack, methodRouter(map[string]http.HandlerFunc{
		"GET": taskHandler.GetStats,
	})))

	mux.HandleFunc("/api/tasks/batch", wrap(middlewareStack, methodRouter(map[string]http.HandlerFunc{
		"POST": taskHandler.BatchOperation,
	})))

	// Base tasks endpoint
	mux.HandleFunc("/api/tasks", wrap(middlewareStack, methodRouter(map[string]http.HandlerFunc{
		"GET":  taskHandler.GetAll,
		"POST": taskHandler.Create,
	})))

	// Task by ID endpoints - this needs special handling
	mux.HandleFunc("/api/tasks/", wrap(middlewareStack, taskHandler.HandleTaskWithID))

	return mux
}

// wrap applies middleware to a handler function
func wrap(middleware middleware.MiddlewareFunc, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		middleware(http.HandlerFunc(handler)).ServeHTTP(w, r)
	}
}

// methodRouter routes requests based on HTTP method
func methodRouter(routes map[string]http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if handler, exists := routes[r.Method]; exists {
			handler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
