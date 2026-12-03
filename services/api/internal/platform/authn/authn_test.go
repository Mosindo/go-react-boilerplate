package authn

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

type fakeSessions struct{ active bool }

func (f fakeSessions) IsSessionActive(context.Context, string, string) (bool, error) {
	return f.active, nil
}

func TestSignAndVerify(t *testing.T) {
	token, err := Sign(secret, "user-1", "session-1", time.Minute, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	claims, err := NewVerifier(secret, fakeSessions{active: true}).Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if claims.UserID != "user-1" || claims.SessionID != "session-1" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestVerifyRejectsRevokedSession(t *testing.T) {
	token, _ := Sign(secret, "user-1", "session-1", time.Minute, time.Now())
	_, err := NewVerifier(secret, fakeSessions{active: false}).Verify(context.Background(), token)
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestParseRejectsExpiredWrongSecretAndAlg(t *testing.T) {
	v := NewVerifier(secret, nil)

	expired, _ := Sign(secret, "u", "s", time.Minute, time.Now().Add(-2*time.Hour))
	if _, err := v.Parse(expired); err == nil {
		t.Fatal("expired token must be rejected")
	}

	other, _ := Sign([]byte("another-secret-another-secret-123"), "u", "s", time.Minute, time.Now())
	if _, err := v.Parse(other); err == nil {
		t.Fatal("token signed with another secret must be rejected")
	}

	hs512 := jwt.NewWithClaims(jwt.SigningMethodHS512, Claims{
		UserID: "u", SessionID: "s",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: issuer, Subject: "u",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	})
	signed, _ := hs512.SignedString(secret)
	if _, err := v.Parse(signed); err == nil {
		t.Fatal("non HS256 token must be rejected")
	}

	noExp := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID: "u", SessionID: "s",
		RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: "u"},
	})
	signed, _ = noExp.SignedString(secret)
	if _, err := v.Parse(signed); err == nil {
		t.Fatal("token without expiration must be rejected")
	}

	unsigned := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{UserID: "u", SessionID: "s"})
	signed, _ = unsigned.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := v.Parse(signed); err == nil {
		t.Fatal("alg=none token must be rejected")
	}
}
