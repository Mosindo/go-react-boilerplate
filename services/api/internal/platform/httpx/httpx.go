// Package httpx contains small helpers that keep handlers thin and responses
// consistent: every error is returned as {"error": "<message>", "code": "<code>"}.
package httpx

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// APIError is a client-facing error with a stable machine-readable code.
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

func NewError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

var (
	ErrUnauthorized = NewError(http.StatusUnauthorized, "unauthorized", "authentication required")
	ErrNotFound     = NewError(http.StatusNotFound, "not_found", "resource not found")
	ErrInternal     = NewError(http.StatusInternalServerError, "internal_error", "something went wrong, please try again")
)

// Fail writes the error. Known *APIError values are returned as-is; anything
// else is logged and hidden behind a generic 500 so internals never leak.
func Fail(c *gin.Context, operation string, err error) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
		apiErr = ErrInternal
	} else if apiErr.Status >= http.StatusInternalServerError {
		logger.LogHandlerError(c, operation, apiErr.Status, err)
	}
	c.AbortWithStatusJSON(apiErr.Status, gin.H{"error": apiErr.Message, "code": apiErr.Code})
}

// BindJSON decodes the body into dst and writes a 400 on failure.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		logger.LogHandlerError(c, "bind", http.StatusBadRequest, err)
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "code": "invalid_request"})
		return false
	}
	return true
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// IsUUID validates identifiers before they reach SQL so malformed ids return
// a clean 400/404 instead of a database cast error.
func IsUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

// UUIDParam reads a path parameter and writes a 404 when it is not a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.TrimSpace(c.Param(name))
	if !IsUUID(value) {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": ErrNotFound.Message, "code": ErrNotFound.Code})
		return "", false
	}
	return strings.ToLower(value), true
}

// QueryLimit parses ?limit= and clamps it to [1, max].
func QueryLimit(c *gin.Context, fallback, max int) int {
	raw := strings.TrimSpace(c.Query("limit"))
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return fallback
	}
	if parsed > max {
		return max
	}
	return parsed
}

// NoStore marks the response as private and non-cacheable.
func NoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}
