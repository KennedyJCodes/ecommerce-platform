package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	stderrors "errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	appErrors "github.com/KennedyJCodes/ecommerce-platform/pkg/errors"
	"github.com/gorilla/mux"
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

			attrs := []slog.Attr{
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("remote_ip", remoteIP(r.RemoteAddr)),
				slog.String("user_agent", r.UserAgent()),
				slog.Int("status", rw.statusCode),
				slog.Int64("bytes", rw.bytes),
				slog.Duration("duration", duration),
				slog.Bool("slow", slow),
				slog.String("request_id", requestID),
			}
			if route := currentRoute(r); route != "" {
				attrs = append(attrs, slog.String("route", route))
			}
			if rw.userID != nil {
				attrs = append(attrs, slog.Any("user_id", rw.userID))
			}
			if err := rw.requestError(); err != nil {
				attrs = append(attrs, errorAttrs(err)...)
			}
			slog.LogAttrs(r.Context(), level, "HTTP request", attrs...)
		})
	}
}

func remoteIP(remoteAddr string) string {
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return ip
}

func currentRoute(r *http.Request) string {
	if route := mux.CurrentRoute(r); route != nil {
		pattern, err := route.GetPathTemplate()
		if err == nil {
			return pattern
		}
	}
	return ""
}

// SetLoggedUserID records the authenticated identity for the request summary.
// It is a no-op when request logging is not wrapping the response writer.
func SetLoggedUserID(w http.ResponseWriter, userID any) {
	if writer, ok := w.(interface{ SetLogUserID(any) }); ok {
		writer.SetLogUserID(userID)
	}
}

func (rw *ResponseWriter) SetLogUserID(userID any) { rw.userID = userID }

func errorAttrs(err error) []slog.Attr {
	attrs := []slog.Attr{slog.String("error", err.Error())}
	var appErr *appErrors.AppError
	if stderrors.As(err, &appErr) {
		if appErr.InternalMessage != "" {
			attrs = append(attrs, slog.String("internal_message", appErr.InternalMessage))
		}
		attrs = append(attrs, slog.Int("error_status", appErr.Code))
	}
	if cause := stderrors.Unwrap(err); cause != nil {
		attrs = append(attrs, slog.String("cause", cause.Error()))
	}
	return attrs
}

// ErrorRecorder is implemented by the request logging writer to collect the
// detailed error until the request's single log entry is emitted.
func (rw *ResponseWriter) RecordError(err error) {
	if err != nil {
		rw.err = err
	}
}

func (rw *ResponseWriter) requestError() error { return rw.err }

func (rw *ResponseWriter) Write(p []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(p)
	rw.bytes += int64(n)
	return n, err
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
	err        error
	bytes      int64
	userID     any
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
