package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

func validClaims() jwt.MapClaims {
	return jwt.MapClaims{
		"uid": "user-1",
		"sid": "session-1",
		"typ": "access",
		"exp": time.Now().Add(time.Minute).Unix(),
	}
}

func TestParseAccessTokenAcceptsValidToken(t *testing.T) {
	claims, err := ParseAccessToken(testSecret, sign(t, jwt.SigningMethodHS256, testSecret, validClaims()))
	if err != nil {
		t.Fatalf("expected valid token: %v", err)
	}
	if claims.UserID != "user-1" || claims.SessionID != "session-1" {
		t.Fatalf("unexpected claims %+v", claims)
	}
}

func TestParseAccessTokenRejections(t *testing.T) {
	expired := validClaims()
	expired["exp"] = time.Now().Add(-time.Minute).Unix()

	noExp := validClaims()
	delete(noExp, "exp")

	noUID := validClaims()
	delete(noUID, "uid")

	wrongType := validClaims()
	wrongType["typ"] = "refresh"

	cases := map[string]string{
		"expired":     sign(t, jwt.SigningMethodHS256, testSecret, expired),
		"no exp":      sign(t, jwt.SigningMethodHS256, testSecret, noExp),
		"no uid":      sign(t, jwt.SigningMethodHS256, testSecret, noUID),
		"wrong typ":   sign(t, jwt.SigningMethodHS256, testSecret, wrongType),
		"wrong key":   sign(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-xx"), validClaims()),
		"hs512":       sign(t, jwt.SigningMethodHS512, testSecret, validClaims()),
		"none alg":    sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, validClaims()),
		"garbage":     "not-a-token",
		"empty token": "",
	}
	for name, token := range cases {
		if _, err := ParseAccessToken(testSecret, token); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

func TestRequireUserChecksSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	token := sign(t, jwt.SigningMethodHS256, testSecret, validClaims())
	cases := map[string]struct {
		active bool
		err    error
		want   int
	}{
		"live session":     {active: true, want: http.StatusOK},
		"revoked session":  {active: false, want: http.StatusUnauthorized},
		"database failure": {err: errors.New("db down"), want: http.StatusServiceUnavailable},
	}
	for name, tc := range cases {
		r := gin.New()
		r.GET("/", RequireUser(testSecret, func(_ context.Context, userID, sessionID string) (bool, error) {
			if userID != "user-1" || sessionID != "session-1" {
				t.Errorf("%s: unexpected ids %q %q", name, userID, sessionID)
			}
			return tc.active, tc.err
		}), func(c *gin.Context) { c.Status(http.StatusOK) })
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: expected %d, got %d", name, tc.want, rec.Code)
		}
	}
}
