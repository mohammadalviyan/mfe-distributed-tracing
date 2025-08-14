package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/getsentry/sentry-go"
)

// Recovery middleware recovers from panics and reports to Sentry
func Recovery() MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					// Get stack trace
					stack := debug.Stack()

					// Get hub from context
					hub := sentry.GetHubFromContext(r.Context())
					if hub == nil {
						hub = sentry.CurrentHub()
					}

					// Log locally first
					fmt.Printf("Panic recovered: %v\n%s\n", err, stack)

					// Capture exception with proper context
					hub.WithScope(func(scope *sentry.Scope) {
						scope.SetLevel(sentry.LevelError)
						scope.SetTag("error.type", "panic")
						scope.SetContext("panic", map[string]interface{}{
							"error":  fmt.Sprintf("%v", err),
							"stack":  string(stack),
							"url":    r.URL.String(),
							"method": r.Method,
						})

						// Use CaptureException for better formatting
						hub.CaptureException(fmt.Errorf("panic: %v", err))
					})

					// Return 500 error
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
