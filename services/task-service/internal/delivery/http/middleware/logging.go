package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/getsentry/sentry-go"
)

// Logging middleware logs requests with trace ID
func Logging() MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Get trace ID from context
			var traceID string
			if span := sentry.SpanFromContext(r.Context()); span != nil {
				traceID = span.TraceID.String()
			}

			// Wrap response writer
			wrapped := &loggingResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			// Process request
			next.ServeHTTP(wrapped, r)

			// Log request
			duration := time.Since(start)
			log.Printf(
				"[%s] %s %s %d %v trace_id=%s bytes=%d",
				r.Method,
				r.RemoteAddr,
				r.URL.Path,
				wrapped.statusCode,
				duration,
				traceID,
				wrapped.bytesWritten,
			)
		})
	}
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	written      bool
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	if !lrw.written {
		lrw.statusCode = code
		lrw.ResponseWriter.WriteHeader(code)
		lrw.written = true
	}
}

func (lrw *loggingResponseWriter) Write(b []byte) (int, error) {
	if !lrw.written {
		lrw.WriteHeader(http.StatusOK)
	}
	n, err := lrw.ResponseWriter.Write(b)
	lrw.bytesWritten += n
	return n, err
}
