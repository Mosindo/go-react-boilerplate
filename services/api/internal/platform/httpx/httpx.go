// Package httpx holds small, dependency-free helpers shared by feature handlers:
// consistent error envelopes, pagination parsing and identifier validation.
package httpx

import (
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

// Fail writes a JSON error with a stable machine-readable code and logs the cause.
func Fail(c *gin.Context, status int, code, message string, cause error) {
	if cause != nil {
		logger.LogHandlerError(c, code, status, cause)
	}
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// Limit parses a positive page size, falling back to def and capping at max.
func Limit(raw string, def, max int) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return def
	}
	if v > max {
		return max
	}
	return v
}

// Offset parses a non-negative offset, capped to keep queries cheap.
func Offset(raw string) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 0 {
		return 0
	}
	if v > 10_000 {
		return 10_000
	}
	return v
}

// IsUUID reports whether v is a canonical 8-4-4-4-12 hexadecimal UUID.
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

// Internal reports an unexpected failure without leaking details to clients.
func Internal(c *gin.Context, operation string, err error) {
	logger.LogHandlerError(c, operation, 500, err)
	c.AbortWithStatusJSON(500, ErrorResponse{Error: "something went wrong", Code: "internal_error"})
}
