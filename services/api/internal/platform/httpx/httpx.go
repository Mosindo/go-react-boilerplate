// Package httpx holds small, dependency-free helpers shared by every feature
// handler: consistent error payloads, identity extraction and input parsing.
package httpx

import (
	"encoding/base64"
	"encoding/json"
	"errors"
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

// Fail writes a consistent error payload and logs the underlying cause.
func Fail(c *gin.Context, status int, code, message string, cause error) {
	if cause == nil {
		cause = errors.New(code)
	}
	logger.LogHandlerError(c, c.FullPath(), status, cause)
	c.AbortWithStatusJSON(status, ErrorResponse{Error: message, Code: code})
}

// BadRequest is a shortcut for validation failures.
func BadRequest(c *gin.Context, code, message string) {
	Fail(c, http.StatusBadRequest, code, message, nil)
}

// Internal hides internal failures behind a generic message.
func Internal(c *gin.Context, err error) {
	Fail(c, http.StatusInternalServerError, "internal_error", "Une erreur inattendue est survenue.", err)
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString("userID")
}

// BindJSON binds and validates a JSON body, answering 400 on failure.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		Fail(c, http.StatusBadRequest, "invalid_request", "Requête invalide.", err)
		return false
	}
	return true
}

// UUIDParam reads a path parameter and validates it as a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.TrimSpace(c.Param(name))
	if !IsUUID(value) {
		BadRequest(c, "invalid_id", "Identifiant invalide.")
		return "", false
	}
	return strings.ToLower(value), true
}

// IsUUID validates the canonical 8-4-4-4-12 hexadecimal representation.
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

// Offset parses a non-negative "offset" query parameter (capped to avoid deep scans).
func Offset(c *gin.Context) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(c.Query("offset")))
	if err != nil || parsed < 0 {
		return 0
	}
	if parsed > 10_000 {
		return 10_000
	}
	return parsed
}

// Cursor is an opaque keyset pagination position (timestamp + tie-breaking id).
type Cursor struct {
	At time.Time `json:"t"`
	ID string    `json:"i"`
}

func EncodeCursor(at time.Time, id string) string {
	raw, _ := json.Marshal(Cursor{At: at.UTC(), ID: id})
	return base64.RawURLEncoding.EncodeToString(raw)
}

// DecodeCursor returns nil for an empty cursor and an error for a malformed one.
func DecodeCursor(raw string) (*Cursor, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if len(raw) > 200 {
		return nil, errors.New("cursor too long")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, err
	}
	var cursor Cursor
	if err := json.Unmarshal(decoded, &cursor); err != nil {
		return nil, err
	}
	if !IsUUID(cursor.ID) || cursor.At.IsZero() {
		return nil, errors.New("invalid cursor")
	}
	return &cursor, nil
}

// CursorQuery reads the "cursor" query parameter, answering 400 when malformed.
func CursorQuery(c *gin.Context) (*Cursor, bool) {
	cursor, err := DecodeCursor(c.Query("cursor"))
	if err != nil {
		Fail(c, http.StatusBadRequest, "invalid_cursor", "Pagination invalide.", err)
		return nil, false
	}
	return cursor, true
}
