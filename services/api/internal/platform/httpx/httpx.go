// Package httpx holds small, dependency-free helpers shared by feature handlers:
// identifier validation, pagination parsing and consistent error responses.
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
}

// IsUUID reports whether v is a canonical 36-character UUID string.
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
			continue
		}
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return false
		}
	}
	return true
}

// ParseLimit parses a positive page size, falling back to def and capping at max.
func ParseLimit(raw string, def, max int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || parsed <= 0 {
		return def
	}
	if parsed > max {
		return max
	}
	return parsed
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// PathUUID validates a UUID path parameter (lower-cased) and writes a 400 when invalid.
func PathUUID(c *gin.Context, name, operation string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		Fail(c, http.StatusBadRequest, operation, "invalid "+name, nil)
		return "", false
	}
	return value, true
}

// Fail logs the error (when present) and writes the JSON error envelope.
func Fail(c *gin.Context, status int, operation, message string, err error) {
	if err != nil {
		logger.LogHandlerError(c, operation, status, err)
	}
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message})
}
