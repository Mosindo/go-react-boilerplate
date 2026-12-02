package middleware

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return s
}

func TestParseAccessToken(t *testing.T) {
	valid := jwt.MapClaims{"uid": "u1", "sid": "s1", "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix()}

	uid, sid, err := ParseAccessToken(testSecret, sign(t, jwt.SigningMethodHS256, testSecret, valid))
	if err != nil || uid != "u1" || sid != "s1" {
		t.Fatalf("expected valid token, got uid=%q sid=%q err=%v", uid, sid, err)
	}

	cases := map[string]string{
		"wrong secret": sign(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-xx"), valid),
		"hs512":        sign(t, jwt.SigningMethodHS512, testSecret, valid),
		"none":         sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"expired":      sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u1", "sid": "s1", "exp": time.Now().Add(-time.Minute).Unix()}),
		"no exp":       sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u1", "sid": "s1"}),
		"no uid":       sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"sid": "s1", "exp": time.Now().Add(time.Minute).Unix()}),
		"no sid":       sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u1", "exp": time.Now().Add(time.Minute).Unix()}),
		"garbage":      "not-a-token",
	}
	for name, token := range cases {
		if _, _, err := ParseAccessToken(testSecret, token); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}
