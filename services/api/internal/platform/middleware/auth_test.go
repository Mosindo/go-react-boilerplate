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
		t.Fatal(err)
	}
	return s
}

func TestParseAccessTokenValid(t *testing.T) {
	tok := sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u", "sid": "s", "exp": time.Now().Add(time.Minute).Unix()})
	uid, sid, err := ParseAccessToken(testSecret, tok)
	if err != nil || uid != "u" || sid != "s" {
		t.Fatalf("unexpected result %q %q %v", uid, sid, err)
	}
}

func TestParseAccessTokenRejects(t *testing.T) {
	cases := map[string]string{
		"missing exp": sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u", "sid": "s"}),
		"expired":     sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u", "sid": "s", "exp": time.Now().Add(-time.Minute).Unix()}),
		"hs512":       sign(t, jwt.SigningMethodHS512, testSecret, jwt.MapClaims{"uid": "u", "sid": "s", "exp": time.Now().Add(time.Minute).Unix()}),
		"wrong key":   sign(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-xx"), jwt.MapClaims{"uid": "u", "sid": "s", "exp": time.Now().Add(time.Minute).Unix()}),
		"no uid":      sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"sid": "s", "exp": time.Now().Add(time.Minute).Unix()}),
		"none alg":    sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, jwt.MapClaims{"uid": "u", "sid": "s", "exp": time.Now().Add(time.Minute).Unix()}),
	}
	for name, tok := range cases {
		if _, _, err := ParseAccessToken(testSecret, tok); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}
