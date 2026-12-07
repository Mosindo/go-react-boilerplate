package middleware

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var testSecret = []byte("unit-test-secret-with-enough-length-0123456789")

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestParseAccessToken(t *testing.T) {
	valid := jwt.MapClaims{"uid": "u1", "oid": "o1", "sid": "s1", "exp": time.Now().Add(time.Minute).Unix()}
	claims, err := ParseAccessToken(testSecret, sign(t, jwt.SigningMethodHS256, testSecret, valid))
	if err != nil || claims.UserID != "u1" || claims.SessionID != "s1" {
		t.Fatalf("expected valid token, got %+v %v", claims, err)
	}

	cases := map[string]string{
		"wrong secret": sign(t, jwt.SigningMethodHS256, []byte("another-secret-another-secret-12345"), valid),
		"hs512":        sign(t, jwt.SigningMethodHS512, testSecret, valid),
		"no exp":       sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u1", "oid": "o1", "sid": "s1"}),
		"expired":      sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"uid": "u1", "oid": "o1", "sid": "s1", "exp": time.Now().Add(-time.Minute).Unix()}),
		"missing uid":  sign(t, jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"oid": "o1", "sid": "s1", "exp": time.Now().Add(time.Minute).Unix()}),
		"none alg":     sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid),
		"garbage":      "not-a-token",
	}
	for name, token := range cases {
		if _, err := ParseAccessToken(testSecret, token); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}
