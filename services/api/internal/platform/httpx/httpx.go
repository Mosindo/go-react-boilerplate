// Package httpx contains small helpers shared by feature handlers.
package httpx

import (
	"net/http"
	"strconv"
	"strings"

	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorBody is the single error envelope returned by the API.
type ErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail writes a consistent error response. Typed application errors are exposed
// with their own message; anything else becomes an opaque 500.
func Fail(c *gin.Context, operation string, err error) {
	if appErr, ok := apperrors.As(err); ok {
		if appErr.Status >= 500 {
			logger.LogHandlerError(c, operation, appErr.Status, err)
		} else {
			logger.LogHandlerEvent(c, operation+".rejected", appErr.Status, map[string]string{"code": appErr.Code})
		}
		c.AbortWithStatusJSON(appErr.Status, ErrorBody{Error: appErr.Message, Code: appErr.Code})
		return
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorBody{Error: "internal error", Code: "internal"})
}

// BindJSON decodes the JSON body and reports a uniform 400 on failure.
func BindJSON(c *gin.Context, operation string, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		logger.LogHandlerError(c, operation+".bind", http.StatusBadRequest, err)
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Error: "invalid request body", Code: "invalid_request"})
		return false
	}
	return true
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// UUIDParam validates a UUID path parameter and writes a 400 when invalid.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Error: "invalid " + name, Code: "invalid_id"})
		return "", false
	}
	return value, true
}

// QueryLimit parses ?limit= and clamps it to [1, max], using fallback when absent or invalid.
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

// IsUUID reports whether v is a canonical 36-char hex UUID.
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

// NoStore marks a response as non-cacheable (private user data).
func NoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}
