// Package httpx holds small Gin helpers shared by every feature: a consistent
// error envelope, authenticated-user lookup and strict query parsing.
package httpx

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorResponse is the single error shape returned by the API.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail writes an error response and logs it with the operation name.
func Fail(c *gin.Context, operation string, status int, code, message string, err error) {
	if err != nil {
		logger.LogHandlerError(c, operation, status, err)
	}
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

// BadRequest is a shortcut for validation failures.
func BadRequest(c *gin.Context, operation, code, message string, err error) {
	Fail(c, operation, http.StatusBadRequest, code, message, err)
}

// Internal hides the underlying error from the client.
func Internal(c *gin.Context, operation string, err error) {
	Fail(c, operation, http.StatusInternalServerError, "internal_error", "something went wrong, please retry", err)
}

// UserID returns the authenticated user id set by middleware.RequireUser.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// IsUUID validates the canonical 8-4-4-4-12 hexadecimal UUID format.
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

// UUIDParam reads a path parameter and validates it as a UUID. On failure it
// writes a 400 response and returns ok=false.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		BadRequest(c, "validate."+name, "invalid_id", "invalid "+name, nil)
		return "", false
	}
	return value, true
}

// Limit parses ?limit= with a default and an upper bound. Invalid values are
// rejected rather than silently replaced so clients notice their bugs.
func Limit(c *gin.Context, fallback, max int) (int, bool) {
	raw := strings.TrimSpace(c.Query("limit"))
	if raw == "" {
		return fallback, true
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 || parsed > max {
		BadRequest(c, "validate.limit", "invalid_limit", "limit must be between 1 and "+strconv.Itoa(max), err)
		return 0, false
	}
	return parsed, true
}

// Offset parses ?offset= (non-negative, bounded to keep queries cheap).
func Offset(c *gin.Context) (int, bool) {
	raw := strings.TrimSpace(c.Query("offset"))
	if raw == "" {
		return 0, true
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 0 || parsed > 10_000 {
		BadRequest(c, "validate.offset", "invalid_offset", "offset must be between 0 and 10000", err)
		return 0, false
	}
	return parsed, true
}

// TimeCursor parses an optional RFC3339 cursor query parameter.
func TimeCursor(c *gin.Context, name string) (*time.Time, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		BadRequest(c, "validate."+name, "invalid_cursor", name+" must be an RFC3339 timestamp", err)
		return nil, false
	}
	return &parsed, true
}

// BindJSON binds and validates a JSON body, answering 400 on failure.
func BindJSON(c *gin.Context, operation string, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		BadRequest(c, operation+".bind", "invalid_request", "invalid request body", err)
		return false
	}
	return true
}

// LimitBody caps request bodies so a client cannot stream unbounded payloads.
func LimitBody(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}
