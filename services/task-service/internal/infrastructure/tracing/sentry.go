package tracing

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
)

// InitSentry initializes Sentry SDK with distributed tracing support
func InitSentry(dsn, environment, release string) error {
	if dsn == "" {
		log.Println("Warning: SENTRY_DSN is empty, Sentry will not be initialized")
		return nil
	}

	return sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		Environment:      environment,
		Release:          release,
		TracesSampleRate: getSampleRate(environment),
		EnableTracing:    true,
		Debug:            isDebugMode(environment), // Enable debug for development
		ServerName:       "task-service",
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			// Add custom context
			if event.Contexts == nil {
				event.Contexts = make(map[string]sentry.Context)
			}
			event.Contexts["app"] = sentry.Context{
				"service": "task-service",
				"version": release,
			}

			// Log events in debug mode
			if isDebugMode(environment) {
				log.Printf("[Sentry] Sending %s event: %s", event.Level, event.Message)
			}

			return event
		},
	})
}

// getSampleRate returns environment-specific sample rate
func getSampleRate(env string) float64 {
	switch env {
	case "development":
		return 1.0 // 100% in dev
	case "staging":
		return 0.1 // 10% in staging
	case "production":
		return 0.01 // 1% in production
	default:
		return 0.01
	}
}

// isDebugMode returns true if environment should enable debug mode
func isDebugMode(env string) bool {
	return env == "development" || env == "dev" || env == "local"
}

// Flush waits for all events to be sent
func Flush(timeout time.Duration) {
	sentry.Flush(timeout)
}

// StartSpan creates a new span from context
func StartSpan(ctx context.Context, op, description string) (*sentry.Span, context.Context) {
	span := sentry.StartSpan(ctx, op)
	span.Description = description
	return span, span.Context()
}

// CaptureError captures an error with context
func CaptureError(ctx context.Context, err error) {
	if err == nil {
		return
	}

	hub := sentry.GetHubFromContext(ctx)
	if hub == nil {
		hub = sentry.CurrentHub()
	}

	// Log error locally in debug mode
	if hub != nil && hub.Client() != nil && hub.Client().Options().Debug {
		log.Printf("[Sentry] Capturing error: %v", err)
	}

	hub.CaptureException(err)
}

// CaptureErrorWithMessage captures an error with additional message
func CaptureErrorWithMessage(ctx context.Context, err error, message string) {
	if err == nil {
		return
	}

	hub := sentry.GetHubFromContext(ctx)
	if hub == nil {
		hub = sentry.CurrentHub()
	}

	hub.WithScope(func(scope *sentry.Scope) {
		scope.SetContext("error_info", map[string]interface{}{
			"message": message,
			"error":   err.Error(),
		})

		// Log error locally in debug mode
		if hub.Client() != nil && hub.Client().Options().Debug {
			log.Printf("[Sentry] Capturing error with message '%s': %v", message, err)
		}

		hub.CaptureException(err)
	})
}

// SetTag sets a tag on the current scope
func SetTag(ctx context.Context, key, value string) {
	if hub := sentry.GetHubFromContext(ctx); hub != nil {
		hub.Scope().SetTag(key, value)
	}
}

// SetUser sets user context
func SetUser(ctx context.Context, userID string) {
	if hub := sentry.GetHubFromContext(ctx); hub != nil {
		hub.Scope().SetUser(sentry.User{
			ID: userID,
		})
	}
}

// ExtractTraceContext extracts trace context from HTTP headers
func ExtractTraceContext(r *http.Request) (*sentry.Span, bool) {
	traceHeader := r.Header.Get("sentry-trace")
	if traceHeader == "" {
		return nil, false
	}

	// Continue transaction from incoming trace header
	ctx := sentry.SetHubOnContext(r.Context(), sentry.CurrentHub().Clone())

	// Create transaction name from request - more descriptive
	transactionName := fmt.Sprintf("%s %s", r.Method, getCleanPath(r.URL.Path))

	transaction := sentry.StartTransaction(ctx, transactionName)
	transaction.Op = "http.server"
	transaction.SetContext("http", map[string]interface{}{
		"method": r.Method,
		"url":    r.URL.String(),
	})

	// Set the parent trace ID if we can parse it
	if parentTraceID, ok := parseTraceHeader(traceHeader); ok {
		transaction.SetTag("parent_trace_id", parentTraceID)
	}

	return transaction, true
}

// getCleanPath creates a clean path for transaction naming
func getCleanPath(path string) string {
	// Replace UUIDs and numbers with placeholders for better grouping
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if isUUID(part) {
			parts[i] = ":id"
		} else if isNumeric(part) {
			parts[i] = ":id"
		}
	}
	return strings.Join(parts, "/")
}

// isUUID checks if string is a UUID
func isUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return false
			}
		} else if !isHexDigit(c) {
			return false
		}
	}
	return true
}

// isNumeric checks if string is numeric
func isNumeric(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// isHexDigit checks if character is a hex digit
func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// parseTraceHeader parses the sentry-trace header to extract trace ID
func parseTraceHeader(header string) (string, bool) {
	// sentry-trace format: {trace_id}-{span_id}-{sampled}
	parts := strings.Split(header, "-")
	if len(parts) >= 1 {
		return parts[0], true
	}
	return "", false
}
