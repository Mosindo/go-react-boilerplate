package middleware

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type fakeSessions struct{ active bool }

func (f fakeSessions) IsSessionActive(context.Context, string, string) (bool, error) {
	return f.active, nil
}

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func signed(t *testing.T, method jwt.SigningMethod, claims jwt.MapClaims, key any) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return token
}

func validClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{"uid": "u1", "sid": "s1", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix()}
}

func TestValidateAcceptsValidToken(t *testing.T) {
	v := NewTokenValidator(testSecret, fakeSessions{active: true})
	identity, err := v.Validate(context.Background(), signed(t, jwt.SigningMethodHS256, validClaims(), testSecret))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if identity.UserID != "u1" || identity.SessionID != "s1" {
		t.Fatalf("unexpected identity %#v", identity)
	}
}

func TestValidateRejectsBadTokens(t *testing.T) {
	v := NewTokenValidator(testSecret, fakeSessions{active: true})

	noExp := validClaims()
	delete(noExp, "exp")
	expired := validClaims()
	expired["exp"] = time.Now().Add(-time.Minute).Unix()
	noSession := validClaims()
	delete(noSession, "sid")

	cases := map[string]string{
		"missing exp":  signed(t, jwt.SigningMethodHS256, noExp, testSecret),
		"expired":      signed(t, jwt.SigningMethodHS256, expired, testSecret),
		"missing sid":  signed(t, jwt.SigningMethodHS256, noSession, testSecret),
		"wrong secret": signed(t, jwt.SigningMethodHS256, validClaims(), []byte("another-secret-another-secret-123")),
		"hs512":        signed(t, jwt.SigningMethodHS512, validClaims(), testSecret),
		"none":         signed(t, jwt.SigningMethodNone, validClaims(), jwt.UnsafeAllowNoneSignatureType),
		"garbage":      "not-a-token",
	}
	for name, token := range cases {
		if _, err := v.Validate(context.Background(), token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s: expected ErrInvalidToken, got %v", name, err)
		}
	}
}

func TestValidateRejectsRevokedSession(t *testing.T) {
	v := NewTokenValidator(testSecret, fakeSessions{active: false})
	_, err := v.Validate(context.Background(), signed(t, jwt.SigningMethodHS256, validClaims(), testSecret))
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected revoked session to be rejected, got %v", err)
	}
}
