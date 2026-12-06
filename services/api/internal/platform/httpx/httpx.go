// Package httpx holds small, shared HTTP helpers for Gin handlers:
// consistent error payloads, authenticated user lookup and input parsing.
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

// Fail writes an error payload and logs it with the request context.
func Fail(c *gin.Context, status int, code, message string, err error) {
	if err != nil {
		logger.LogHandlerError(c, code, status, err)
	}
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

func BadRequest(c *gin.Context, code, message string) {
	Fail(c, http.StatusBadRequest, code, message, nil)
}

func NotFound(c *gin.Context, message string) {
	Fail(c, http.StatusNotFound, "not_found", message, nil)
}

func Internal(c *gin.Context, operation string, err error) {
	Fail(c, http.StatusInternalServerError, "internal_error", "Une erreur inattendue est survenue.", wrapOp(operation, err))
}

// InvalidBody reports a JSON binding/validation error without leaking internals.
func InvalidBody(c *gin.Context, err error) {
	Fail(c, http.StatusBadRequest, "invalid_request", "Requête invalide.", err)
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// SessionID returns the authenticated session id set by the auth middleware.
func SessionID(c *gin.Context) string {
	return c.GetString("sessionID")
}

// Limit parses a positive page size, clamped to [1, max].
func Limit(raw string, fallback, max int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || parsed <= 0 {
		return fallback
	}
	if parsed > max {
		return max
	}
	return parsed
}

// Offset parses a non-negative offset, clamped to max to keep queries bounded.
func Offset(raw string, max int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || parsed < 0 {
		return 0
	}
	if parsed > max {
		return max
	}
	return parsed
}

// IsUUID reports whether v is a canonical (hyphenated, 36 chars) UUID.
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

// UUIDParam reads a UUID path parameter or writes a 400 and returns false.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		BadRequest(c, "invalid_id", "Identifiant invalide.")
		return "", false
	}
	return value, true
}

type opError struct {
	op  string
	err error
}

func (e opError) Error() string {
	if e.err == nil {
		return e.op
	}
	return e.op + ": " + e.err.Error()
}

func wrapOp(op string, err error) error {
	return opError{op: op, err: err}
}
