package authn

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type fakeSessions struct{ active bool }

func (f fakeSessions) IsSessionActive(context.Context, string, string) (bool, error) {
	return f.active, nil
}

func TestSignAndVerify(t *testing.T) {
	a := NewAuthenticator([]byte("0123456789abcdef0123456789abcdef"), fakeSessions{active: true})
	token, err := a.Sign("11111111-1111-1111-1111-111111111111", "22222222-2222-2222-2222-222222222222")
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	identity, err := a.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if identity.UserID != "11111111-1111-1111-1111-111111111111" || identity.SessionID != "22222222-2222-2222-2222-222222222222" {
		t.Fatalf("unexpected identity %+v", identity)
	}
}

func TestVerifyRejectsRevokedSession(t *testing.T) {
	a := NewAuthenticator([]byte("0123456789abcdef0123456789abcdef"), fakeSessions{active: false})
	token, _ := a.Sign("u", "s")
	if _, err := a.Verify(context.Background(), token); err == nil {
		t.Fatal("expected revoked session to be rejected")
	}
}

func TestParseRejectsTamperedAndForeignTokens(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	a := NewAuthenticator(secret, nil)

	other := NewAuthenticator([]byte("another-secret-another-secret-xx"), nil)
	foreign, _ := other.Sign("u", "s")
	if _, err := a.Parse(foreign); err == nil {
		t.Fatal("expected token signed with another secret to be rejected")
	}

	hs512 := jwt.NewWithClaims(jwt.SigningMethodHS512, Claims{
		UserID: "u", SessionID: "s",
		RegisteredClaims: jwt.RegisteredClaims{Subject: "u", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))},
	})
	signed, _ := hs512.SignedString(secret)
	if _, err := a.Parse(signed); err == nil {
		t.Fatal("expected HS512 token to be rejected")
	}

	noExp := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: "u", SessionID: "s", RegisteredClaims: jwt.RegisteredClaims{Subject: "u"}})
	signed, _ = noExp.SignedString(secret)
	if _, err := a.Parse(signed); err == nil {
		t.Fatal("expected token without exp to be rejected")
	}

	none := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{UserID: "u", SessionID: "s"})
	signed, _ = none.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := a.Parse(signed); err == nil {
		t.Fatal("expected alg=none token to be rejected")
	}
}

func TestParseRejectsExpiredToken(t *testing.T) {
	a := NewAuthenticator([]byte("0123456789abcdef0123456789abcdef"), nil)
	a.now = func() time.Time { return time.Now().Add(-time.Hour) }
	token, _ := a.Sign("u", "s")
	a.now = time.Now
	if _, err := a.Parse(token); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}
