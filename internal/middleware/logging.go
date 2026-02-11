package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

// responseWriter wraps http.ResponseWriter to capture status code
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
	bytes      int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (lrw *loggingResponseWriter) Write(b []byte) (int, error) {
	size, err := lrw.ResponseWriter.Write(b)
	lrw.bytes += size
	return size, err
}

// LoggingMiddleware logs HTTP requests with structured logging
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap response writer to capture status code
		lrw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Get logger from context (includes request ID)
		logger := log.Ctx(r.Context())

		// Build base log event
		logEvent := logger.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent())

		// Log request body for POST/PUT/PATCH requests
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH" {
			if r.Body != nil {
				// Read body
				bodyBytes, err := io.ReadAll(r.Body)
				if err == nil {
					// Restore body for handlers to read
					r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

					// Try to parse as JSON for structured logging
					var bodyJSON map[string]interface{}
					if json.Unmarshal(bodyBytes, &bodyJSON) == nil {
						// Sanitize sensitive fields (if any)
						sanitizeBody(bodyJSON)
						logEvent = logEvent.Interface("request_body", bodyJSON)
					} else {
						// If not JSON, log as string (truncated)
						bodyStr := string(bodyBytes)
						if len(bodyStr) > 500 {
							bodyStr = bodyStr[:500] + "... (truncated)"
						}
						logEvent = logEvent.Str("request_body", bodyStr)
					}
				}
			}
		}

		// Log incoming request
		logEvent.Msg("Incoming request")

		// Process request
		next.ServeHTTP(lrw, r)

		// Log response
		duration := time.Since(start)
		logger.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", lrw.statusCode).
			Int("bytes", lrw.bytes).
			Dur("duration_ms", duration).
			Msg("Request completed")
	})
}

// sanitizeBody removes or masks sensitive fields from request body
func sanitizeBody(body map[string]interface{}) {
	// List of sensitive field names to sanitize
	sensitiveFields := []string{"password", "secret", "token", "api_key", "credit_card"}

	for _, field := range sensitiveFields {
		if _, exists := body[field]; exists {
			body[field] = "***REDACTED***"
		}
	}
}
