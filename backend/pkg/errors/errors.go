// Package errors provides structured HTTP error handling with status codes and error wrapping.
// It implements a consistent error format for web applications and REST APIs, supporting:
// - HTTP status code association
// - Error message standardization
// - Error type checking
// - Error cause wrapping
package errors

import (
	stderrors "errors"
	"fmt"
	"net/http"
)

// AppError represents an application error with HTTP metadata and optional cause.
// Use constructor functions (NewBadRequestError, etc.) to create properly initialized instances.
type AppError struct {
	Code            int
	Message         string // Safe message sent to the client
	InternalMessage string // Detailed message for internal logging (never sent to client)
	Err             error
}

// Error implements the error interface, formatting the error with code and internal details.
// Includes InternalMessage and wrapped error for server-side logging.
func (e *AppError) Error() string {
	msg := e.Message
	if e.InternalMessage != "" {
		msg = e.InternalMessage
	}
	if e.Err != nil {
		return fmt.Sprintf("(%d) %s: %v", e.Code, msg, e.Err)
	}
	return fmt.Sprintf("(%d) %s", e.Code, msg)
}

// Unwrap implements the error unwrapping interface for error chain inspection.
// Enables usage with errors.Is() and errors.As() from the standard library.
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithError attaches the original cause to the AppError instance. Because
// AppError.Unwrap returns this cause, errors.Is and errors.As can inspect the
// complete chain without losing the original error.
// Returns the modified AppError to enable method chaining.
func (e *AppError) WithError(err error) *AppError {
	e.Err = err
	return e
}

// Error constructors ---------------------------------------------------------

// NewError creates an AppError for one of the shared messages in
// error_messages.go. Messages that describe an internal failure default to
// HTTP 500; known client errors receive their matching HTTP status.
func NewError(message string) *AppError {
	switch message {
	case ErrUserAlreadyExists, ErrEmailAlreadyExists:
		return NewConflictError(message)
	case ErrUserNotFound, ErrCommentNotFound, ErrCSRFTokenNotFound:
		return NewNotFoundError(message)
	case ErrInvalidCredentials, ErrTokenValidation, ErrInvalidCSRFToken,
		ErrCSRFTokenExpired, ErrUnauthorized:
		return NewAuthError(message)
	case ErrTooManyRequests, ErrRateLimitExceeded, ErrTooManyVerificationAttempts:
		return NewTooManyRequestsError(message)
	case ErrEmptyField, ErrInvalidFormat, ErrInvalidLength, ErrInvalidCharacters,
		ErrInvalidUsername, ErrInvalidPassword, ErrInvalidEmail, ErrInvalidRequest:
		return NewValidationError(message)
	case ErrMethodNotAllowed:
		return NewMethodNotAllowedError(message)
	case ErrUnsupportedMediaType:
		return NewUnsupportedMediaTypeError(message)
	case ErrRequestBodyTooLarge:
		return NewRequestEntityTooLargeError(message)
	case ErrForbidden:
		return NewForbiddenError(message)
	default:
		return NewInternalError(message)
	}
}

// NewBadRequestError creates 400 Bad Request error for invalid client requests.
func NewBadRequestError(message string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: message,
	}
}

// NewConflictError creates 409 Conflict error for resource state conflicts
func NewConflictError(message string) *AppError {
	return &AppError{
		Code:    http.StatusConflict,
		Message: message,
	}
}

// NewMethodNotAllowedError creates 405 Method Not Allowed.
func NewMethodNotAllowedError(message string) *AppError {
	return &AppError{
		Code:    http.StatusMethodNotAllowed,
		Message: message,
	}
}

// NewInternalError creates 500 Internal Server Error for unexpected failures.
// The message parameter is stored as InternalMessage for logging purposes.
// The client-facing Message is always "Internal Server Error" to avoid leaking
// implementation details.
func NewInternalError(message string) *AppError {
	return &AppError{
		Code:            http.StatusInternalServerError,
		Message:         "Internal Server Error",
		InternalMessage: message,
	}
}

// NewAuthError creates 401 Unauthorized error for authentication failures
func NewAuthError(message string) *AppError {
	return &AppError{
		Code:    http.StatusUnauthorized,
		Message: message,
	}
}

// NewTooManyRequestsError creates 429 Too Many Requests for rate limiting
func NewTooManyRequestsError(message string) *AppError {
	return &AppError{
		Code:    http.StatusTooManyRequests,
		Message: message,
	}
}

// NewNotFoundError creates 404 Not Found for missing resources
func NewNotFoundError(message string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: message,
	}
}

// NewForbiddenError creates 403 Forbidden for unauthorized access attempts
func NewForbiddenError(message string) *AppError {
	return &AppError{
		Code:    http.StatusForbidden,
		Message: message,
	}
}

// NewUnsupportedMediaTypeError creates 415 Unsupported Media Type for invalid Content-Type.
func NewUnsupportedMediaTypeError(message string) *AppError {
	return &AppError{
		Code:    http.StatusUnsupportedMediaType,
		Message: message,
	}
}

// NewRequestEntityTooLargeError creates 413 Payload Too Large for oversized request bodies.
func NewRequestEntityTooLargeError(message string) *AppError {
	return &AppError{
		Code:    http.StatusRequestEntityTooLarge,
		Message: message,
	}
}

// NewValidationError creates 422 Unprocessable Entity for validation failures
func NewValidationError(message string) *AppError {
	return &AppError{
		Code:    http.StatusUnprocessableEntity,
		Message: message,
	}
}

// Error type checkers ---------------------------------------------------------

// IsNotFound checks if error is 404 Not Found type
// Works with both AppError instances and wrapped errors
func IsNotFound(err error) bool {
	return hasStatus(err, http.StatusNotFound)
}

// IsAuthError checks if error is 401 Unauthorized type
// Useful for differentiating authentication failures
func IsAuthError(err error) bool {
	return hasStatus(err, http.StatusUnauthorized)
}

// IsValidationError checks if error is 422 Unprocessable Entity type
// Identifies validation failures from business logic
func IsValidationError(err error) bool {
	return hasStatus(err, http.StatusUnprocessableEntity)
}

// IsInternalError checks if error is 500 Internal Server Error type
// Helps distinguish system errors from client errors
func IsInternalError(err error) bool {
	return hasStatus(err, http.StatusInternalServerError)
}

func hasStatus(err error, status int) bool {
	var appErr *AppError
	return stderrors.As(err, &appErr) && appErr.Code == status
}
