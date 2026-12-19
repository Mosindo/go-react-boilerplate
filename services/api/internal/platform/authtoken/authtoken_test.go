package authtoken

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestIssueAndParse(t *testing.T) {
	token, err := Issue(secret, "user-1", "session-1", PurposeAccess, time.Minute, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	claims, err := Parse(secret, token, PurposeAccess)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != "user-1" || claims.SessionID != "session-1" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestParseRejectsWrongPurpose(t *testing.T) {
	token, _ := Issue(secret, "user-1", "session-1", PurposeRealtime, time.Minute, time.Now())
	if _, err := Parse(secret, token, PurposeAccess); err == nil {
		t.Fatal("expected realtime ticket to be rejected as access token")
	}
}

func TestParseRejectsExpired(t *testing.T) {
	token, _ := Issue(secret, "user-1", "session-1", PurposeAccess, time.Minute, time.Now().Add(-time.Hour))
	if _, err := Parse(secret, token, PurposeAccess); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	token, _ := Issue(secret, "user-1", "session-1", PurposeAccess, time.Minute, time.Now())
	if _, err := Parse([]byte("another-secret-another-secret-123"), token, PurposeAccess); err == nil {
		t.Fatal("expected token signed with another secret to be rejected")
	}
}

func TestParseRejectsNoneAndOtherAlgorithms(t *testing.T) {
	claims := Claims{UserID: "u", SessionID: "s", Purpose: PurposeAccess, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: Issuer, Audience: jwt.ClaimStrings{Audience}, Subject: "u",
		IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}}
	none, _ := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := Parse(secret, none, PurposeAccess); err == nil {
		t.Fatal("expected alg=none to be rejected")
	}
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(secret)
	if _, err := Parse(secret, hs512, PurposeAccess); err == nil {
		t.Fatal("expected HS512 to be rejected")
	}
}

func TestParseRequiresExpiration(t *testing.T) {
	claims := Claims{UserID: "u", SessionID: "s", Purpose: PurposeAccess, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: Issuer, Audience: jwt.ClaimStrings{Audience}, Subject: "u", IssuedAt: jwt.NewNumericDate(time.Now()),
	}}
	token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if _, err := Parse(secret, token, PurposeAccess); err == nil {
		t.Fatal("expected token without exp to be rejected")
	}
}
