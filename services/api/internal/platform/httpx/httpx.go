// Package httpx contains small, shared helpers used by every feature handler
// so that request parsing and error payloads stay consistent across the API.
package httpx

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ContextUserID is the gin context key holding the authenticated user id.
const ContextUserID = "userID"

// ContextSessionID is the gin context key holding the authenticated session id.
const ContextSessionID = "sessionID"

// ErrorBody is the single error shape returned by the API.
type ErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail writes a JSON error with a stable machine-readable code.
func Fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorBody{Error: message, Code: code})
}

// FailInternal logs the underlying error and writes a generic 500 response.
func FailInternal(c *gin.Context, operation string, err error) {
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	Fail(c, http.StatusInternalServerError, "internal_error", "something went wrong")
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString(ContextUserID)
}

// BindJSON decodes the body into dst and writes a 400 on failure.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		logger.LogHandlerError(c, "bind_json", http.StatusBadRequest, err)
		Fail(c, http.StatusBadRequest, "invalid_request", "invalid request body")
		return false
	}
	return true
}

// ParseLimit validates an optional `limit` query parameter.
func ParseLimit(c *gin.Context, fallback, max int) (int, bool) {
	raw := strings.TrimSpace(c.Query("limit"))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 || value > max {
		Fail(c, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and "+strconv.Itoa(max))
		return 0, false
	}
	return value, true
}

// UUIDParam reads a path parameter and validates that it is a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		Fail(c, http.StatusBadRequest, "invalid_id", "invalid "+name)
		return "", false
	}
	return value, true
}

// OptionalUUIDQuery reads an optional query parameter that must be a UUID when present.
func OptionalUUIDQuery(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Query(name)))
	if value == "" {
		return "", true
	}
	if !IsUUID(value) {
		Fail(c, http.StatusBadRequest, "invalid_cursor", "invalid "+name)
		return "", false
	}
	return value, true
}

// IsUUID reports whether v is a canonical 36 character UUID string.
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

// NoStore disables caching for responses containing personal data.
func NoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}

// Case maps a domain error to an HTTP response.
type Case struct {
	Err     error
	Status  int
	Code    string
	Message string
}

// FailWith writes the response of the first matching case, or a 500.
func FailWith(c *gin.Context, operation string, err error, cases ...Case) {
	for _, cs := range cases {
		if errors.Is(err, cs.Err) {
			logger.LogHandlerError(c, operation, cs.Status, err)
			Fail(c, cs.Status, cs.Code, cs.Message)
			return
		}
	}
	FailInternal(c, operation, err)
}
