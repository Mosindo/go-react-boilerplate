// Package httpx contains small, shared HTTP helpers used by every feature
// handler: consistent error payloads, identity extraction and input parsing.
package httpx

import (
	"errors"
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

// APIError maps a domain error to an HTTP status, a stable machine-readable
// code and a human-readable message.
type APIError struct {
	Status  int
	Code    string
	Message string
}

// ErrorMapping is an ordered list of domain error -> APIError translations.
type ErrorMapping map[error]APIError

// Fail writes a JSON error payload and aborts the request.
func Fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

// FailBadRequest is a shortcut for request validation errors.
func FailBadRequest(c *gin.Context, operation string, err error) {
	logger.LogHandlerError(c, operation, http.StatusBadRequest, err)
	Fail(c, http.StatusBadRequest, "invalid_request", "invalid request")
}

// HandleError translates err using mapping, falling back to a 500. Every
// error is logged with the operation name.
func HandleError(c *gin.Context, operation string, err error, mapping ErrorMapping) {
	for target, apiErr := range mapping {
		if errors.Is(err, target) {
			logger.LogHandlerError(c, operation, apiErr.Status, err)
			Fail(c, apiErr.Status, apiErr.Code, apiErr.Message)
			return
		}
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	Fail(c, http.StatusInternalServerError, "internal_error", "something went wrong, please try again")
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// SessionID returns the authenticated session id set by the auth middleware.
func SessionID(c *gin.Context) string {
	return c.GetString("sessionID")
}

// Limit parses a bounded positive "limit" query parameter.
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

// Offset parses a non-negative "offset" query parameter, capped to avoid
// pathological deep scans.
func Offset(c *gin.Context) int {
	raw := strings.TrimSpace(c.Query("offset"))
	if raw == "" {
		return 0
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 0 {
		return 0
	}
	if parsed > 10_000 {
		return 10_000
	}
	return parsed
}

// UUIDParam returns the named path parameter if it is a canonical UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		Fail(c, http.StatusBadRequest, "invalid_id", "invalid "+name)
		return "", false
	}
	return value, true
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
		default:
			if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
				return false
			}
		}
	}
	return true
}

// NoStore marks a response as non-cacheable (tokens, private data).
func NoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}
