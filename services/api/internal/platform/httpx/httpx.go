// Package httpx holds small helpers shared by every feature handler.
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

func Abort(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

// Fail maps a service error to an HTTP response. Business errors (*apperr.Error) are
// returned as-is; anything else is logged and hidden behind a generic 500.
func Fail(c *gin.Context, operation string, err error) {
	if appErr, ok := apperr.As(err); ok {
		if appErr.Status >= http.StatusInternalServerError {
			logger.LogHandlerError(c, operation, appErr.Status, err)
		}
		Abort(c, appErr.Status, appErr.Code, appErr.Message)
		return
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	Abort(c, http.StatusInternalServerError, "internal_error", "Une erreur inattendue est survenue.")
}

// BindJSON decodes the request body and answers 400 on failure.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		logger.LogHandlerError(c, "bind_json", http.StatusBadRequest, err)
		Abort(c, http.StatusBadRequest, "invalid_request", "Requête invalide.")
		return false
	}
	return true
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// UUIDParam reads a path parameter and validates it as a UUID, answering 400 otherwise.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		Abort(c, http.StatusBadRequest, "invalid_id", "Identifiant invalide.")
		return "", false
	}
	return value, true
}

// Limit parses a ?limit= query value bounded to [1, max].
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

func NoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}
