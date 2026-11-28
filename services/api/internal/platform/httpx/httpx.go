// Package httpx holds the small HTTP conventions shared by every feature:
// error payloads, identity extraction and parameter validation.
package httpx

import (
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorResponse is the single error shape returned by the API.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail writes a JSON error and logs it with request context.
func Fail(c *gin.Context, status int, code, message string, cause error) {
	if cause != nil {
		logger.LogHandlerError(c, code, status, cause)
	}
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

// Internal hides the underlying error from the client.
func Internal(c *gin.Context, operation string, cause error) {
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, cause)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{Error: "internal error", Code: "internal_error"})
}

// BadRequest reports an invalid payload.
func BadRequest(c *gin.Context, message string, cause error) {
	Fail(c, http.StatusBadRequest, "invalid_request", message, cause)
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// UUIDParam reads and validates a UUID path parameter. It writes a 400 and
// returns false when the value is not a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		BadRequest(c, "invalid "+name, nil)
		return "", false
	}
	return value, true
}

// Limit parses a "limit" query parameter bounded to [1, max].
func Limit(c *gin.Context, fallback, max int) int {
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

// IsUUID reports whether v is a canonical (hyphenated) UUID.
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
