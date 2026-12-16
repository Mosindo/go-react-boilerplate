// Package httpx holds small HTTP helpers shared by every feature handler so
// responses, pagination and identifier validation stay consistent.
package httpx

import (
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorResponse is the single error envelope returned by the API.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail writes an error envelope. Server-side causes are logged, never returned.
func Fail(c *gin.Context, status int, code, message string, cause error) {
	if cause != nil {
		logger.LogHandlerError(c, code, status, cause)
	}
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

// Internal reports an unexpected failure without leaking details.
func Internal(c *gin.Context, operation string, cause error) {
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, cause)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{Error: "internal error", Code: "internal"})
}

// BadRequest is a shortcut for validation failures.
func BadRequest(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{Error: message, Code: "invalid_request"})
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// SessionID returns the authenticated session id set by the auth middleware.
func SessionID(c *gin.Context) string {
	return c.GetString("sessionID")
}

// Limit parses a positive page size, falling back to def and capping at max.
func Limit(raw string, def, max int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || parsed <= 0 {
		return def
	}
	if parsed > max {
		return max
	}
	return parsed
}

// Offset parses a non-negative offset, capped to avoid pathological scans.
func Offset(raw string) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || parsed < 0 {
		return 0
	}
	if parsed > 10_000 {
		return 10_000
	}
	return parsed
}

// IsUUID validates the canonical 36-character UUID representation.
func IsUUID(v string) bool {
	if len(v) != 36 {
		return false
	}
	for i := 0; i < len(v); i++ {
		ch := v[i]
		switch i {
		case 8, 13, 18, 23:
			if ch != '-' {
				return false
			}
		default:
			if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
				return false
			}
		}
	}
	return true
}

// UUIDParam reads a path parameter and rejects anything that is not a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{Error: "invalid " + name, Code: "invalid_request"})
		return "", false
	}
	return value, true
}
