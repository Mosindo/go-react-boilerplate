package middleware

import (
	"context"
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
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func run(token string, valid bool) int {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/", RequireUser(testSecret, func(context.Context, string, string) bool { return valid }), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code
}

func TestRequireUser(t *testing.T) {
	exp := time.Now().Add(time.Minute).Unix()
	good := jwt.MapClaims{"uid": "u", "sid": "s", "exp": exp}

	if code := run(sign(t, jwt.SigningMethodHS256, testSecret, good), true); code != http.StatusOK {
		t.Fatalf("valid token rejected: %d", code)
	}
	if code := run(sign(t, jwt.SigningMethodHS256, testSecret, good), false); code != http.StatusUnauthorized {
		t.Fatal("revoked session must be rejected")
	}
	if code := run("", true); code != http.StatusUnauthorized {
		t.Fatal("missing token must be rejected")
	}
	if code := run(sign(t, jwt.SigningMethodHS512, testSecret, good), true); code != http.StatusUnauthorized {
		t.Fatal("HS512 must be rejected")
	}
	if code := run(sign(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-123"), good), true); code != http.StatusUnauthorized {
		t.Fatal("wrong key must be rejected")
	}
	noExp := jwt.MapClaims{"uid": "u", "sid": "s"}
	if code := run(sign(t, jwt.SigningMethodHS256, testSecret, noExp), true); code != http.StatusUnauthorized {
		t.Fatal("token without exp must be rejected")
	}
	expired := jwt.MapClaims{"uid": "u", "sid": "s", "exp": time.Now().Add(-time.Minute).Unix()}
	if code := run(sign(t, jwt.SigningMethodHS256, testSecret, expired), true); code != http.StatusUnauthorized {
		t.Fatal("expired token must be rejected")
	}
	noSid := jwt.MapClaims{"uid": "u", "exp": exp}
	if code := run(sign(t, jwt.SigningMethodHS256, testSecret, noSid), true); code != http.StatusUnauthorized {
		t.Fatal("token without sid must be rejected")
	}
}
