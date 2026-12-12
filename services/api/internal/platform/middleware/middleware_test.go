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

var secret = []byte("0123456789abcdef0123456789abcdef")

func token(t *testing.T, method jwt.SigningMethod, key any, claims AccessClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestParseAccessToken(t *testing.T) {
	now := time.Now()
	valid := AccessClaims{UserID: "u", SessionID: "s", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)), IssuedAt: jwt.NewNumericDate(now)}}
	if _, err := ParseAccessToken(secret, token(t, jwt.SigningMethodHS256, secret, valid)); err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}

	noExp := valid
	noExp.ExpiresAt = nil
	expired := valid
	expired.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))
	noSession := valid
	noSession.SessionID = ""

	cases := map[string]string{
		"hs512":      token(t, jwt.SigningMethodHS512, secret, valid),
		"wrong key":  token(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-123"), valid),
		"no exp":     token(t, jwt.SigningMethodHS256, secret, noExp),
		"expired":    token(t, jwt.SigningMethodHS256, secret, expired),
		"no session": token(t, jwt.SigningMethodHS256, secret, noSession),
		"none alg":   token(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"garbage":    "abc.def.ghi",
	}
	for name, tok := range cases {
		if _, err := ParseAccessToken(secret, tok); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}

type fakeSessions struct{ active bool }

func (f fakeSessions) SessionActive(context.Context, string, string) (bool, error) {
	return f.active, nil
}

func TestRequireUserChecksSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now()
	tok := token(t, jwt.SigningMethodHS256, secret, AccessClaims{UserID: "u", SessionID: "s", RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute))}})

	for _, tc := range []struct {
		active bool
		header string
		want   int
	}{
		{true, "Bearer " + tok, http.StatusOK},
		{false, "Bearer " + tok, http.StatusUnauthorized},
		{true, "", http.StatusUnauthorized},
		{true, "Basic abc", http.StatusUnauthorized},
	} {
		r := gin.New()
		r.GET("/", RequireUser(secret, fakeSessions{tc.active}), func(c *gin.Context) { c.String(http.StatusOK, c.GetString("userID")) })
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if tc.header != "" {
			req.Header.Set("Authorization", tc.header)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("active=%v header=%q: got %d want %d", tc.active, tc.header, w.Code, tc.want)
		}
	}
}

func TestRateLimiter(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewRateLimiter(60, 2) // 1 token/s, burst 2
	l.now = func() time.Time { return now }
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("first request should pass")
	}
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("second request should pass (burst)")
	}
	ok, retry := l.Allow("k")
	if ok || retry <= 0 {
		t.Fatalf("third request should be limited, retry=%v", retry)
	}
	if ok, _ := l.Allow("other"); !ok {
		t.Fatal("keys must be independent")
	}
	now = now.Add(time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("bucket should refill")
	}
}
