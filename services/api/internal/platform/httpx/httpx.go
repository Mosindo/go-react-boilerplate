// Package httpx holds small Gin helpers shared by every feature handler:
// consistent error payloads, identity extraction and input parsing.
package httpx

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// ErrorResponse is the single error shape returned by the API.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Fail writes err as a JSON error. AppErrors keep their status and message;
// anything else becomes an opaque 500 and is logged with the operation name.
func Fail(c *gin.Context, operation string, err error) {
	if appErr, ok := platformerrors.As(err); ok {
		if appErr.Status >= http.StatusInternalServerError {
			logger.LogHandlerError(c, operation, appErr.Status, err)
		}
		c.AbortWithStatusJSON(appErr.Status, ErrorResponse{Error: appErr.Message, Code: appErr.Code})
		return
	}
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{Error: "une erreur interne est survenue", Code: "internal"})
}

// BadRequest writes a 400 with the given code and message.
func BadRequest(c *gin.Context, code, message string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorResponse{Error: message, Code: code})
}

// InvalidBody is the response for undecodable or schema-invalid JSON bodies.
func InvalidBody(c *gin.Context, operation string, err error) {
	logger.LogHandlerError(c, operation, http.StatusBadRequest, err)
	BadRequest(c, "invalid_request", "requête invalide")
}

// UserID returns the authenticated user id set by middleware.RequireUser.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// UUIDParam reads a path parameter and validates it is a canonical UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.TrimSpace(c.Param(name))
	if !IsUUID(value) {
		BadRequest(c, "invalid_id", "identifiant invalide")
		return "", false
	}
	return strings.ToLower(value), true
}

// Limit parses ?limit= and clamps it to [1, max]; missing or invalid values
// fall back to def.
func Limit(c *gin.Context, def, max int) int {
	raw := strings.TrimSpace(c.Query("limit"))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

// Cursor is a keyset pagination cursor: items strictly older than
// (CreatedAt, ID) are returned.
type Cursor struct {
	CreatedAt time.Time
	ID        string
}

// ParseCursor decodes "<RFC3339Nano>|<uuid>" from the given query parameter.
// It returns nil when the parameter is absent and false when it is malformed.
func ParseCursor(c *gin.Context, name string) (*Cursor, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	parts := strings.SplitN(raw, "|", 2)
	if len(parts) != 2 || !IsUUID(parts[1]) {
		BadRequest(c, "invalid_cursor", "curseur de pagination invalide")
		return nil, false
	}
	ts, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		BadRequest(c, "invalid_cursor", "curseur de pagination invalide")
		return nil, false
	}
	return &Cursor{CreatedAt: ts, ID: strings.ToLower(parts[1])}, true
}

// EncodeCursor is the inverse of ParseCursor.
func EncodeCursor(createdAt time.Time, id string) string {
	return createdAt.UTC().Format(time.RFC3339Nano) + "|" + id
}

// IsUUID reports whether v is a canonical 8-4-4-4-12 hexadecimal UUID.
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
