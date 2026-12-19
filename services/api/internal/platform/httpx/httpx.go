// Package httpx holds small, shared HTTP helpers so every feature answers
// with the same JSON error shape: {"error": "<message>", "code": "<code>"}.
package httpx

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

const (
	ContextUserID    = "userID"
	ContextSessionID = "sessionID"
)

type ErrorBody struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Mapped describes how a domain error is exposed over HTTP.
type Mapped struct {
	Err     error
	Status  int
	Code    string
	Message string
}

func Error(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorBody{Error: message, Code: code})
}

func BadRequest(c *gin.Context, code, message string) {
	Error(c, http.StatusBadRequest, code, message)
}

// Fail maps a service error to a response using the first matching entry,
// falling back to a generic 500 that never leaks internal details.
func Fail(c *gin.Context, operation string, err error, mappings ...Mapped) {
	for _, m := range mappings {
		if errors.Is(err, m.Err) {
			if m.Status >= 500 {
				logger.LogHandlerError(c, operation, m.Status, err)
			}
			Error(c, m.Status, m.Code, m.Message)
			return
		}
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	Error(c, http.StatusInternalServerError, "internal_error", "something went wrong")
}

// BindJSON decodes the body into dst and answers 400 on failure.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		BadRequest(c, "invalid_request", "invalid request body")
		return false
	}
	return true
}

func UserID(c *gin.Context) string {
	return c.GetString(ContextUserID)
}

// UUIDParam reads a path parameter and validates it is a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		BadRequest(c, "invalid_id", "invalid "+name)
		return "", false
	}
	return value, true
}

// QueryInt parses an optional bounded integer query parameter.
func QueryInt(c *gin.Context, name string, fallback, min, max int) (int, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < min || value > max {
		BadRequest(c, "invalid_query", "invalid "+name)
		return 0, false
	}
	return value, true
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
