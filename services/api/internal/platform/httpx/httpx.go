// Package httpx holds small Gin helpers shared by feature handlers: consistent
// error payloads, strict query parsing and identifier validation.
package httpx

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorResponse is the single error envelope returned by the API.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

var (
	ErrInvalidBody = platformerrors.Invalid("invalid_request", "invalid request body")
	ErrInvalidID   = platformerrors.Invalid("invalid_id", "invalid identifier")
	ErrInvalidPage = platformerrors.Invalid("invalid_pagination", "invalid pagination parameters")
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Fail writes the error response matching err. Unknown errors become a
// generic 500 so internal details never leak to clients.
func Fail(c *gin.Context, operation string, err error) {
	var appErr *platformerrors.Error
	if errors.As(err, &appErr) {
		status := statusForKind(appErr.Kind)
		if status >= http.StatusInternalServerError {
			logger.LogHandlerError(c, operation, status, err)
		}
		c.AbortWithStatusJSON(status, ErrorResponse{Error: appErr.Message, Code: appErr.Code})
		return
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error", Code: "internal_error"})
}

func statusForKind(kind platformerrors.Kind) int {
	switch kind {
	case platformerrors.KindInvalid:
		return http.StatusBadRequest
	case platformerrors.KindUnauthorized:
		return http.StatusUnauthorized
	case platformerrors.KindForbidden:
		return http.StatusForbidden
	case platformerrors.KindNotFound:
		return http.StatusNotFound
	case platformerrors.KindConflict:
		return http.StatusConflict
	case platformerrors.KindTooManyRequests:
		return http.StatusTooManyRequests
	case platformerrors.KindUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// BindJSON decodes and validates the JSON body, failing the request on error.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{Error: ErrInvalidBody.Message, Code: ErrInvalidBody.Code})
		return false
	}
	return true
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// SessionID returns the authenticated session id set by the auth middleware.
func SessionID(c *gin.Context) string {
	return c.GetString("sessionID")
}

func IsUUID(value string) bool {
	return uuidPattern.MatchString(value)
}

// PathUUID reads a UUID path parameter, failing the request when malformed.
func PathUUID(c *gin.Context, name string) (string, bool) {
	value := strings.TrimSpace(c.Param(name))
	if !IsUUID(value) {
		Fail(c, "validate_path_id", ErrInvalidID)
		return "", false
	}
	return strings.ToLower(value), true
}

// QueryLimit parses ?limit= strictly: absent means fallback, anything that is
// not an integer in [1, max] is rejected.
func QueryLimit(c *gin.Context, fallback, max int) (int, bool) {
	raw := strings.TrimSpace(c.Query("limit"))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 || value > max {
		Fail(c, "validate_limit", ErrInvalidPage)
		return 0, false
	}
	return value, true
}

// QueryOptionalUUID parses an optional UUID query parameter (cursor ids).
func QueryOptionalUUID(c *gin.Context, name string) (string, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return "", true
	}
	if !IsUUID(raw) {
		Fail(c, "validate_query_id", ErrInvalidPage)
		return "", false
	}
	return strings.ToLower(raw), true
}
