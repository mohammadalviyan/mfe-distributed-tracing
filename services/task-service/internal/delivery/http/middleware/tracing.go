package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"mfe-app/services/task-service/internal/infrastructure/tracing"

	"github.com/getsentry/sentry-go"
)

// TracingMiddleware implements distributed tracing with Sentry
func TracingMiddleware() MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip health check endpoint
			if r.URL.Path == "/api/health" {
				next.ServeHTTP(w, r)
				return
			}

			// Extract trace context from headers
			ctx := r.Context()
			var transaction *sentry.Span

			// Get route pattern for transaction name
			routePattern := getRoutePattern(r.URL.Path)
			transactionName := fmt.Sprintf("%s %s", r.Method, routePattern)

			if existingTransaction, ok := tracing.ExtractTraceContext(r); ok {
				// Use existing transaction from trace context
				transaction = existingTransaction
				transaction.SetTag("distributed", "true")
				// Update transaction name with clear operation
				transaction.Name = transactionName
				transaction.Description = fmt.Sprintf("HTTP %s %s", r.Method, routePattern)
				transaction.Op = "http.server"
			} else {
				// Start new transaction with clear operation
				transaction = sentry.StartTransaction(ctx, transactionName)
				transaction.Description = fmt.Sprintf("HTTP %s %s", r.Method, routePattern)
				transaction.Op = "http.server"
				transaction.SetTag("distributed", "false")
			}

			defer transaction.Finish()

			// Set transaction data with more detailed information
			transaction.SetData("http.method", r.Method)
			transaction.SetData("http.url", r.URL.String())
			transaction.SetData("http.remote_addr", r.RemoteAddr)
			transaction.SetData("http.user_agent", r.UserAgent())
			transaction.SetData("http.route", routePattern)

			// Add more descriptive tags
			transaction.SetTag("http.method", r.Method)
			transaction.SetTag("http.route", routePattern)
			transaction.SetTag("service", "task-service")

			// Add request ID if available
			if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
				transaction.SetTag("request.id", requestID)
				transaction.SetData("http.request_id", requestID)
			}

			// Create wrapped response writer to capture status code
			wrapped := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			// Add trace headers to response for frontend
			traceHeader := transaction.ToSentryTrace()
			wrapped.Header().Set("sentry-trace", traceHeader)

			// Add baggage header if present
			if baggage := transaction.ToBaggage(); baggage != "" {
				wrapped.Header().Set("baggage", baggage)
			}

			// Store transaction in context
			r = r.WithContext(transaction.Context())

			// Record start time
			start := time.Now()

			// Call next handler
			next.ServeHTTP(wrapped, r)

			// Record duration and status
			duration := time.Since(start)
			transaction.SetData("http.status_code", fmt.Sprintf("%d", wrapped.statusCode))
			transaction.SetData("http.response_time_ms", fmt.Sprintf("%d", duration.Milliseconds()))

			// Set status based on HTTP status code
			if wrapped.statusCode >= 400 && wrapped.statusCode < 500 {
				transaction.Status = sentry.SpanStatusInvalidArgument
				transaction.SetTag("error.type", "client_error")
			} else if wrapped.statusCode >= 500 {
				transaction.Status = sentry.SpanStatusInternalError
				transaction.SetTag("error.type", "server_error")
			} else {
				transaction.Status = sentry.SpanStatusOK
			}

			// Add performance monitoring tags
			if duration > 1000*time.Millisecond {
				transaction.SetTag("performance", "very_slow")
			} else if duration > 200*time.Millisecond {
				transaction.SetTag("performance", "slow")
			} else {
				transaction.SetTag("performance", "fast")
			}

			// Add response size if available
			if wrapped.bytesWritten > 0 {
				transaction.SetData("http.response_size_bytes", fmt.Sprintf("%d", wrapped.bytesWritten))
			}
		})
	}
}

// getRoutePattern extracts route pattern from path
func getRoutePattern(path string) string {
	parts := strings.Split(path, "/")
	for i, part := range parts {
		// Replace UUID patterns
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

func isHexDigit(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// responseWriter wraps http.ResponseWriter to capture status code and bytes written
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	written      bool
}

func (rw *responseWriter) WriteHeader(code int) {
	if !rw.written {
		rw.statusCode = code
		rw.ResponseWriter.WriteHeader(code)
		rw.written = true
	}
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.WriteHeader(http.StatusOK)
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += n
	return n, err
}
