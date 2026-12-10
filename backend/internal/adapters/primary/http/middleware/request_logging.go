package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

const RequestIDHeader = "X-Request-ID"

type requestIDContextKey struct{}

// RequestIDFromContext returns the ID assigned to the current HTTP request.
func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey{}).(string)
	return requestID
}

// TimingConfig contains the threshold used to identify slow requests.
type TimingConfig struct {
	WarningThreshold time.Duration
}

// DefaultTimingConfig creates the default request logging configuration.
func DefaultTimingConfig() *TimingConfig {
	return &TimingConfig{WarningThreshold: 500 * time.Millisecond}
}

// LoggingMiddleware logs each request once, including its method, path, status,
// duration, and whether it exceeded the configured slow-request threshold.
func LoggingMiddleware(config *TimingConfig) Middleware {
	if config == nil {
		config = DefaultTimingConfig()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := newRequestID()
			ctx := context.WithValue(r.Context(), requestIDContextKey{}, requestID)
			r = r.WithContext(ctx)
			w.Header().Set(RequestIDHeader, requestID)

			start := time.Now()
			rw := NewResponseWriter(w)

			next.ServeHTTP(rw, r)

			duration := time.Since(start)
			slow := duration > config.WarningThreshold
			if r.Method == http.MethodGet && r.URL.Path == "/" && rw.statusCode < http.StatusBadRequest && !slow {
				return
			}

			level := slog.LevelInfo
			if rw.statusCode >= http.StatusInternalServerError {
				level = slog.LevelError
			} else if rw.statusCode >= http.StatusBadRequest {
				level = slog.LevelWarn
			} else if slow {
				level = slog.LevelWarn
			}

			slog.LogAttrs(r.Context(), level, "HTTP request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rw.statusCode),
				slog.Duration("duration", duration),
				slog.Bool("slow", slow),
				slog.String("request_id", requestID),
			)
		})
	}
}

func newRequestID() string {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(id[:])
}

// ResponseWriter captures the response status code for request logging.
type ResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

// NewResponseWriter wraps an http.ResponseWriter with status tracking.
func NewResponseWriter(w http.ResponseWriter) *ResponseWriter {
	return &ResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}

// WriteHeader captures and forwards the response status code.
func (rw *ResponseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
