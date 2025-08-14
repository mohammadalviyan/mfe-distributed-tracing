package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
)

// Simple in-memory metrics
var (
	metrics = &MetricsData{
		requests: make(map[string]*RequestMetrics),
	}
	metricsMu sync.RWMutex
)

type MetricsData struct {
	requests map[string]*RequestMetrics
}

type RequestMetrics struct {
	Count       int64
	TotalTime   time.Duration
	StatusCodes map[int]int64
}

// Metrics middleware tracks request metrics
func Metrics() MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrap response writer
			wrapped := &metricsResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			// Process request
			next.ServeHTTP(wrapped, r)

			// Record metrics
			duration := time.Since(start)
			path := getRoutePattern(r.URL.Path)

			metricsMu.Lock()
			if metrics.requests[path] == nil {
				metrics.requests[path] = &RequestMetrics{
					StatusCodes: make(map[int]int64),
				}
			}

			m := metrics.requests[path]
			m.Count++
			m.TotalTime += duration
			m.StatusCodes[wrapped.statusCode]++
			metricsMu.Unlock()

			// Report to Sentry if slow
			if duration > 200*time.Millisecond {
				if span := sentry.SpanFromContext(r.Context()); span != nil {
					span.SetTag("slow_request", "true")
					span.SetData("duration_ms", fmt.Sprintf("%d", duration.Milliseconds()))
				}
			}
		})
	}
}

type metricsResponseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

func (mrw *metricsResponseWriter) WriteHeader(code int) {
	if !mrw.written {
		mrw.statusCode = code
		mrw.ResponseWriter.WriteHeader(code)
		mrw.written = true
	}
}

func (mrw *metricsResponseWriter) Write(b []byte) (int, error) {
	if !mrw.written {
		mrw.WriteHeader(http.StatusOK)
	}
	return mrw.ResponseWriter.Write(b)
}
