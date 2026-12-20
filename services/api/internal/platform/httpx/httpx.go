// Package httpx holds the HTTP conventions shared by every feature:
// error envelopes, request binding, authenticated user lookup and cursors.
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

// Error codes returned in the `code` field of error responses.
const (
	CodeValidation       = "validation_failed"
	CodeUnauthorized     = "unauthorized"
	CodeForbidden        = "forbidden"
	CodeNotFound         = "not_found"
	CodeConflict         = "conflict"
	CodePayloadTooLarge  = "payload_too_large"
	CodeUnsupportedMedia = "unsupported_media_type"
	CodeRateLimited      = "rate_limited"
	CodeInternal         = "internal"
)

// ErrorBody is the JSON envelope for every error response.
type ErrorBody struct {
	Error  string            `json:"error"`
	Code   string            `json:"code"`
	Fields map[string]string `json:"fields,omitempty"`
}

// ValidationError carries per-field messages. Services return it so handlers
// can map it to a 400 response without knowing the rules.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k, v := range e.Fields {
		keys = append(keys, k+": "+v)
	}
	return "validation failed: " + strings.Join(keys, ", ")
}

// NewValidationError builds a ValidationError from field/message pairs.
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{Fields: map[string]string{field: message}}
}

// Fail writes an error response and aborts the chain.
func Fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, ErrorBody{Error: message, Code: code})
}

// FailValidation writes a 400 response with field details.
func FailValidation(c *gin.Context, fields map[string]string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, ErrorBody{
		Error:  "Some fields are invalid.",
		Code:   CodeValidation,
		Fields: fields,
	})
}

// FailInternal logs the underlying error and returns a generic 500.
func FailInternal(c *gin.Context, operation string, err error) {
	logger.LogHandlerError(c, operation, http.StatusInternalServerError, err)
	Fail(c, http.StatusInternalServerError, CodeInternal, "Something went wrong. Please try again.")
}

// HandleValidation writes a 400 if err is a ValidationError and reports whether it did.
func HandleValidation(c *gin.Context, err error) bool {
	var vErr *ValidationError
	if errors.As(err, &vErr) {
		FailValidation(c, vErr.Fields)
		return true
	}
	return false
}

// BindJSON decodes a JSON body strictly (unknown fields rejected) and writes a 400 on failure.
func BindJSON(c *gin.Context, dst any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			Fail(c, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, "Request body is too large.")
			return false
		}
		Fail(c, http.StatusBadRequest, CodeValidation, "Invalid JSON body.")
		return false
	}
	if decoder.More() {
		Fail(c, http.StatusBadRequest, CodeValidation, "Invalid JSON body.")
		return false
	}
	return true
}

// UserID returns the authenticated user id set by the auth middleware.
func UserID(c *gin.Context) string {
	return c.GetString(ContextUserID)
}

// ContextUserID is the gin context key holding the authenticated user id.
const ContextUserID = "userID"

// ContextSessionID is the gin context key holding the authenticated session id.
const ContextSessionID = "sessionID"

// IsUUID reports whether s is a canonical UUID string.
func IsUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return false
			}
		}
	}
	return true
}

// UUIDParam reads a path parameter and writes a 404 when it is not a UUID.
func UUIDParam(c *gin.Context, name string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(c.Param(name)))
	if !IsUUID(value) {
		Fail(c, http.StatusNotFound, CodeNotFound, "Not found.")
		return "", false
	}
	return value, true
}

// Limit parses the `limit` query parameter, clamping it to [1, max].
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

// Cursor is a keyset pagination position (timestamp + tie-breaking id).
type Cursor struct {
	Time time.Time `json:"t"`
	ID   string    `json:"i"`
}

// EncodeCursor serialises a cursor into an opaque URL-safe string.
func EncodeCursor(cur *Cursor) *string {
	if cur == nil {
		return nil
	}
	raw, err := json.Marshal(cur)
	if err != nil {
		return nil
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	return &encoded
}

// ParseCursor reads the `cursor` query parameter. Invalid cursors write a 400.
func ParseCursor(c *gin.Context) (*Cursor, bool) {
	raw := strings.TrimSpace(c.Query("cursor"))
	if raw == "" {
		return nil, true
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || len(decoded) > 256 {
		FailValidation(c, map[string]string{"cursor": "invalid"})
		return nil, false
	}
	var cur Cursor
	if err := json.Unmarshal(decoded, &cur); err != nil || cur.Time.IsZero() || !IsUUID(cur.ID) {
		FailValidation(c, map[string]string{"cursor": "invalid"})
		return nil, false
	}
	return &cur, true
}

// LimitBody caps request bodies to n bytes.
func LimitBody(n int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, n)
		}
		c.Next()
	}
}

// NoStore marks a response as non-cacheable (used for auth responses).
func NoStore(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
}
