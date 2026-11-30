// Package httpx contains small helpers shared by every feature handler:
// consistent error payloads, authenticated user lookup and query parsing.
package httpx

import (
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorResponse is the single error envelope returned by the API.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func statusForKind(kind apperr.Kind) int {
	switch kind {
	case apperr.KindInvalid:
		return http.StatusBadRequest
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindRateLimited:
		return http.StatusTooManyRequests
	case apperr.KindTooLarge:
		return http.StatusRequestEntityTooLarge
	default:
		return http.StatusInternalServerError
	}
}

// Fail writes an error response. Business errors keep their message; any
// other error is logged and reported as a generic internal error so that
// implementation details never leak to clients.
func Fail(c *gin.Context, operation string, err error) {
	if appErr, ok := apperr.As(err); ok {
		status := statusForKind(appErr.Kind)
		if status >= 500 {
			logger.LogHandlerError(c, operation, status, err)
		}
		c.AbortWithStatusJSON(status, ErrorResponse{Error: appErr.Message, Code: appErr.Code})
		return
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{Error: "internal error", Code: "internal"})
}

// BadRequest reports a malformed request (binding failure).
func BadRequest(c *gin.Context, operation string, err error) {
	logger.LogHandlerError(c, operation, http.StatusBadRequest, err)
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request", Code: "invalid_request"})
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// Limit parses a bounded positive "limit" query parameter.
func Limit(c *gin.Context, fallback, max int) int {
	raw := strings.TrimSpace(c.Query("limit"))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return fallback
	}
	if v > max {
		return max
	}
	return v
}

// Offset parses a non-negative "offset" query parameter, capped to avoid
// expensive deep scans.
func Offset(c *gin.Context, max int) int {
	raw := strings.TrimSpace(c.Query("offset"))
	if raw == "" {
		return 0
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0
	}
	if v > max {
		return max
	}
	return v
}

// IsUUID reports whether v is a canonical textual UUID.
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

// UUIDParam reads a path parameter that must be a UUID. It writes a 400
// response and returns false when the value is invalid.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	v := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(v) {
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{Error: "invalid " + name, Code: "invalid_id"})
		return "", false
	}
	return v, true
}
