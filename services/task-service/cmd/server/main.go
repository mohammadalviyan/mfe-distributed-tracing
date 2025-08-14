package main

import (
	"context"
	"log"
	"time"

	"mfe-app/services/task-service/internal/delivery/http/handler"
	"mfe-app/services/task-service/internal/delivery/http/middleware"
	"mfe-app/services/task-service/internal/delivery/http/router"
	"mfe-app/services/task-service/internal/infrastructure/database"
	"mfe-app/services/task-service/internal/infrastructure/tracing"
	"mfe-app/services/task-service/internal/repository/postgres"
	"mfe-app/services/task-service/internal/usecase"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Could not load .env file: %v", err)
	}

	// Initialize Sentry
	err := tracing.InitSentry(
		os.Getenv("SENTRY_DSN"),
		os.Getenv("SENTRY_ENVIRONMENT"),
		os.Getenv("SENTRY_RELEASE"),
	)
	if err != nil {
		log.Printf("Failed to initialize Sentry: %v", err)
	}
	defer tracing.Flush(2 * time.Second)

	// Initialize database
	db, err := database.NewPostgresConnection(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	taskRepo := postgres.NewTaskRepository(db)

	// Initialize use cases
	taskUseCase := usecase.NewTaskUseCase(taskRepo)

	// Initialize handlers
	taskHandler := handler.NewTaskHandler(taskUseCase)

	// Setup middleware stack
	middlewareStack := middleware.Chain(
		middleware.Recovery(),
		middleware.TracingMiddleware(),
		middleware.CORS(os.Getenv("CORS_ORIGINS")),
		middleware.Logging(),
		middleware.Metrics(),
	)

	// Setup router
	r := router.NewRouter(taskHandler, middlewareStack)

	// Get port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create server
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
