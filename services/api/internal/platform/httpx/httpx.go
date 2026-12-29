// Package httpx contains small Gin helpers shared by every feature handler:
// consistent JSON errors, strict input parsing and authenticated user access.
package httpx

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorBody is the single error shape returned by the API.
type ErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail writes err as a JSON error response. Application errors are exposed
// with their status/code/message; any other error becomes a generic 500.
func Fail(c *gin.Context, operation string, err error) {
	if appErr, ok := apperr.As(err); ok {
		if appErr.Status >= http.StatusInternalServerError {
			logger.LogHandlerError(c, operation, appErr.Status, err)
		}
		c.AbortWithStatusJSON(appErr.Status, ErrorBody{Error: appErr.Message, Code: appErr.Code})
		return
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorBody{Error: "internal error", Code: "internal"})
}

// maxJSONBytes caps every JSON request body.
const maxJSONBytes = 1 << 20

// BindJSON decodes the request body into dst and writes a 4xx on failure. The
// size cap is applied here, whatever the declared Content-Type, so that no
// JSON endpoint can be made to buffer an unbounded body.
func BindJSON(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBytes)
	if err := c.ShouldBindJSON(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, ErrorBody{Error: "request body is too large", Code: "body_too_large"})
			return false
		}
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{Error: "invalid request body", Code: "invalid_body"})
		return false
	}
	return true
}

// UserID returns the authenticated user id set by middleware.RequireUser.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// SessionID returns the session behind the access token, set by
// middleware.RequireUser.
func SessionID(c *gin.Context) string {
	return c.GetString("sessionID")
}

// Limit parses a positive page size. Empty means fallback; values above max
// are clamped; anything else invalid returns an error.
func Limit(raw string, fallback, max int) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return 0, apperr.Validation("invalid_limit", "limit must be a positive integer")
	}
	if parsed > max {
		return max, nil
	}
	return parsed, nil
}

// UUIDParam reads a path parameter and validates it as a canonical UUID.
func UUIDParam(c *gin.Context, name string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		return "", apperr.Validation("invalid_"+name, name+" must be a valid id")
	}
	return value, nil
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
