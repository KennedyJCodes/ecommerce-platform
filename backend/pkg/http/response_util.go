// Package http provides response handling utilities for HTTP APIs.
// It includes helpers for standardized JSON responses and error handling integration with the application's error types.
package http

import (
	"encoding/json"
	stderrors "errors"
	"log/slog"
	"net/http"

	"github.com/KennedyJCodes/ecommerce-platform/pkg/errors"
)

// SendJSONResponse sends a JSON-encoded response with proper headers and status code.
// Sets the Content-Type header to "application/json" and encodes the provided data.
// Note: If JSON encoding fails, this will send a partial response header. Consider using error handling middleware to catch encoding errors.
func SendJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("error encoding JSON response", slog.Any("error", err))
	}
}

// HandleError processes application errors and sends appropriate HTTP responses.
// Recognizes errors of type *errors.AppError to send structured responses with
// proper status codes and safe messages. Falls back to 500 Internal Server Error
// for unexpected error types. Internal error details are logged server-side and
// never exposed to the client.
func HandleError(w http.ResponseWriter, err error) {
	if recorder, ok := w.(interface{ RecordError(error) }); ok {
		recorder.RecordError(err)
	} else {
		logRequestError(w, err)
	}
	var appErr *errors.AppError
	if stderrors.As(err, &appErr) {
		http.Error(w, appErr.Message, appErr.Code)
		return
	}
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

func logRequestError(w http.ResponseWriter, err error) {
	var appErr *errors.AppError
	if stderrors.As(err, &appErr) {
		if appErr.Code >= http.StatusInternalServerError {
			slog.Error("request failed", errorLogAttrs(w, err, appErr.Code)...)
		} else {
			slog.Warn("request failed", errorLogAttrs(w, err, appErr.Code)...)
		}
		return
	}

	slog.Error("unexpected request error", errorLogAttrs(w, err, http.StatusInternalServerError)...)
}

func errorLogAttrs(w http.ResponseWriter, err error, status int) []any {
	attrs := []any{slog.Any("error", err), slog.Int("status", status)}
	var appErr *errors.AppError
	if stderrors.As(err, &appErr) {
		reason := appErr.Message
		if appErr.InternalMessage != "" {
			reason = appErr.InternalMessage
			attrs = append(attrs, slog.String("internal_message", appErr.InternalMessage))
		}
		attrs = append(attrs, slog.String("reason", reason))
		if appErr.Err != nil {
			attrs = append(attrs, slog.Any("cause", appErr.Err))
		}
	}
	if requestID := w.Header().Get("X-Request-ID"); requestID != "" {
		attrs = append(attrs, slog.String("request_id", requestID))
	}
	return attrs
}
