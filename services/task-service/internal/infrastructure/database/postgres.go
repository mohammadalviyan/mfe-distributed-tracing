package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/getsentry/sentry-go"
	_ "github.com/lib/pq"
)

// NewPostgresConnection creates a new PostgreSQL connection
func NewPostgresConnection(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(90 * time.Second)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// RunMigrations runs database migrations
func RunMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE TABLE IF NOT EXISTS tasks (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title VARCHAR(255) NOT NULL,
			description TEXT,
			completed BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
			completed_at TIMESTAMP WITH TIME ZONE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_completed ON tasks(completed)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_tasks_title_search ON tasks USING gin(to_tsvector('english', title))`,
		// Trigger for updated_at
		`CREATE OR REPLACE FUNCTION update_updated_at_column()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = CURRENT_TIMESTAMP;
			RETURN NEW;
		END;
		$$ language 'plpgsql'`,
		`DROP TRIGGER IF EXISTS update_tasks_updated_at ON tasks`,
		`CREATE TRIGGER update_tasks_updated_at BEFORE UPDATE ON tasks
		FOR EACH ROW EXECUTE FUNCTION update_updated_at_column()`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}

// TracedQuery executes a query with Sentry tracing
func TracedQuery(ctx context.Context, db *sql.DB, op, query string, args ...interface{}) (*sql.Rows, error) {
	span := sentry.StartSpan(ctx, "db.query")
	span.Description = fmt.Sprintf("Database Query: %s", op)
	span.Op = "db.query"
	defer span.Finish()

	span.SetData("db.system", "postgresql")
	span.SetData("db.operation", op)
	span.SetData("db.statement", query)
	if len(args) > 0 {
		span.SetData("db.args_count", fmt.Sprintf("%d", len(args)))
	}

	start := time.Now()
	rows, err := db.QueryContext(span.Context(), query, args...)
	duration := time.Since(start)

	span.SetData("db.duration_ms", fmt.Sprintf("%d", duration.Milliseconds()))

	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		span.SetData("db.error", err.Error())
		sentry.CaptureException(err)
	} else {
		span.Status = sentry.SpanStatusOK
	}

	return rows, err
}

// TracedQueryRow executes a single row query with Sentry tracing
func TracedQueryRow(ctx context.Context, db *sql.DB, op, query string, args ...interface{}) *sql.Row {
	span := sentry.StartSpan(ctx, "db.query")
	span.Description = fmt.Sprintf("Database QueryRow: %s", op)
	span.Op = "db.query"
	defer span.Finish()

	span.SetData("db.system", "postgresql")
	span.SetData("db.operation", op)
	span.SetData("db.statement", query)
	if len(args) > 0 {
		span.SetData("db.args_count", fmt.Sprintf("%d", len(args)))
	}

	start := time.Now()
	row := db.QueryRowContext(span.Context(), query, args...)
	duration := time.Since(start)

	span.SetData("db.duration_ms", fmt.Sprintf("%d", duration.Milliseconds()))
	span.Status = sentry.SpanStatusOK

	return row
}

// TracedExec executes a statement with Sentry tracing
func TracedExec(ctx context.Context, db *sql.DB, op, query string, args ...interface{}) (sql.Result, error) {
	span := sentry.StartSpan(ctx, "db.exec")
	span.Description = fmt.Sprintf("Database Exec: %s", op)
	span.Op = "db.exec"
	defer span.Finish()

	span.SetData("db.system", "postgresql")
	span.SetData("db.operation", op)
	span.SetData("db.statement", query)
	if len(args) > 0 {
		span.SetData("db.args_count", fmt.Sprintf("%d", len(args)))
	}

	start := time.Now()
	result, err := db.ExecContext(span.Context(), query, args...)
	duration := time.Since(start)

	span.SetData("db.duration_ms", fmt.Sprintf("%d", duration.Milliseconds()))

	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		span.SetData("db.error", err.Error())
		sentry.CaptureException(err)
	} else {
		span.Status = sentry.SpanStatusOK
		// Add rows affected for exec operations
		if rowsAffected, err := result.RowsAffected(); err == nil {
			span.SetData("db.rows_affected", fmt.Sprintf("%d", rowsAffected))
		}
	}

	return result, err
}
