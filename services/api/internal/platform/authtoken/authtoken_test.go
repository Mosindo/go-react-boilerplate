package authtoken

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestSignVerifyRoundTrip(t *testing.T) {
	token, err := Sign(secret, "user-1", "session-1", time.Now())
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	claims, err := Verify(secret, token)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if claims.UserID != "user-1" || claims.SessionID != "session-1" {
		t.Fatalf("unexpected claims %+v", claims)
	}
}

func TestVerifyRejectsExpired(t *testing.T) {
	token, _ := Sign(secret, "user-1", "session-1", time.Now().Add(-2*TTL))
	if _, err := Verify(secret, token); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestVerifyRejectsWrongSecret(t *testing.T) {
	token, _ := Sign(secret, "user-1", "session-1", time.Now())
	if _, err := Verify([]byte("another-secret-another-secret-123"), token); err == nil {
		t.Fatal("expected wrong secret to be rejected")
	}
}

func TestVerifyRejectsMissingExpiry(t *testing.T) {
	claims := Claims{UserID: "u", SessionID: "s", RegisteredClaims: jwt.RegisteredClaims{Issuer: Issuer, Audience: jwt.ClaimStrings{Audience}}}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if _, err := Verify(secret, token); err == nil {
		t.Fatal("expected token without exp to be rejected")
	}
}

func TestVerifyRejectsOtherAlgorithms(t *testing.T) {
	claims := Claims{UserID: "u", SessionID: "s", RegisteredClaims: jwt.RegisteredClaims{
		Issuer: Issuer, Audience: jwt.ClaimStrings{Audience}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}}
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(secret)
	if _, err := Verify(secret, hs512); err == nil {
		t.Fatal("expected HS512 token to be rejected")
	}
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := Verify(secret, none); err == nil {
		t.Fatal("expected alg=none token to be rejected")
	}
}

func TestVerifyRejectsWrongAudience(t *testing.T) {
	claims := Claims{UserID: "u", SessionID: "s", RegisteredClaims: jwt.RegisteredClaims{
		Issuer: Issuer, Audience: jwt.ClaimStrings{"someone-else"}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if _, err := Verify(secret, token); err == nil {
		t.Fatal("expected wrong audience to be rejected")
	}
}
