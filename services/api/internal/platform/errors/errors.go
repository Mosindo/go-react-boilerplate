// Package platformerrors defines the typed errors services return so that
// handlers can map them to HTTP responses without knowing business rules.
package platformerrors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError is a business error that is safe to show to API clients.
type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string {
	return e.Code + ": " + e.Message
}

func newAppError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

func BadRequest(code, message string) *AppError {
	return newAppError(http.StatusBadRequest, code, message)
}

func Unauthorized(code, message string) *AppError {
	return newAppError(http.StatusUnauthorized, code, message)
}

func Forbidden(code, message string) *AppError {
	return newAppError(http.StatusForbidden, code, message)
}

func NotFound(code, message string) *AppError {
	return newAppError(http.StatusNotFound, code, message)
}

func Conflict(code, message string) *AppError {
	return newAppError(http.StatusConflict, code, message)
}

func TooLarge(code, message string) *AppError {
	return newAppError(http.StatusRequestEntityTooLarge, code, message)
}

func Unsupported(code, message string) *AppError {
	return newAppError(http.StatusUnsupportedMediaType, code, message)
}

// As extracts an AppError from an error chain.
func As(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

func Wrap(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", operation, err)
}
