// Package httpx holds the shared HTTP conventions of the API: typed application errors,
// consistent JSON error responses, request binding and common parameter parsing.
package httpx

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// Error is an expected, client-facing failure. Services return it; handlers render it.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func NewError(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func BadRequest(code, message string) *Error {
	return NewError(http.StatusBadRequest, code, message)
}

func Unauthorized(code, message string) *Error {
	return NewError(http.StatusUnauthorized, code, message)
}

func Forbidden(code, message string) *Error {
	return NewError(http.StatusForbidden, code, message)
}

func NotFound(code, message string) *Error {
	return NewError(http.StatusNotFound, code, message)
}

func Conflict(code, message string) *Error {
	return NewError(http.StatusConflict, code, message)
}

// ErrorBody is the JSON shape of every error response.
type ErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail renders err as JSON and aborts the request. Unknown errors become a generic 500
// and are logged without leaking internals to the client.
func Fail(c *gin.Context, operation string, err error) {
	var appErr *Error
	if errors.As(err, &appErr) {
		if appErr.Status >= http.StatusInternalServerError {
			logger.LogHandlerError(c, operation, appErr.Status, err)
		}
		c.AbortWithStatusJSON(appErr.Status, ErrorBody{Error: appErr.Message, Code: appErr.Code})
		return
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorBody{Error: "internal server error", Code: "internal_error"})
}

// BindJSON decodes the body into dst and renders a 400 on failure.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Error: "invalid request body", Code: "invalid_request"})
		return false
	}
	return true
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString(ContextUserID)
}

const (
	ContextUserID    = "userID"
	ContextSessionID = "sessionID"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID reports whether value is a canonical UUID string.
func IsUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

// UUIDParam reads a path parameter and validates it as a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.TrimSpace(c.Param(name))
	if !IsUUID(value) {
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Error: "invalid " + name, Code: "invalid_id"})
		return "", false
	}
	return strings.ToLower(value), true
}

// QueryInt parses an optional integer query parameter bounded to [minValue, maxValue].
func QueryInt(c *gin.Context, name string, fallback, minValue, maxValue int) (int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minValue || value > maxValue {
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{
			Error: fmt.Sprintf("%s must be an integer between %d and %d", name, minValue, maxValue),
			Code:  "invalid_query",
		})
		return 0, false
	}
	return value, true
}
