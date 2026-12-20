package authtoken

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

func TestIssueAndParse(t *testing.T) {
	tok, err := Issue(secret, "user-1", "session-1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	claims, err := Parse(secret, tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != "user-1" || claims.SessionID != "session-1" {
		t.Fatalf("unexpected claims %+v", claims)
	}
}

func TestParseRejectsInvalidTokens(t *testing.T) {
	expired, _ := Issue(secret, "u", "s", time.Now().Add(-time.Hour))
	otherSecret, _ := Issue([]byte("another-secret-another-secret-xx"), "u", "s", time.Now())

	none := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{UserID: "u", SessionID: "s",
		RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: "u", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}})
	noneTok, _ := none.SignedString(jwt.UnsafeAllowNoneSignatureType)

	hs512 := jwt.NewWithClaims(jwt.SigningMethodHS512, Claims{UserID: "u", SessionID: "s",
		RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: "u", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}})
	hs512Tok, _ := hs512.SignedString(secret)

	noExp := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: "u", SessionID: "s",
		RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: "u"}})
	noExpTok, _ := noExp.SignedString(secret)

	missingSession := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{UserID: "u",
		RegisteredClaims: jwt.RegisteredClaims{Issuer: issuer, Subject: "u", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}})
	missingSessionTok, _ := missingSession.SignedString(secret)

	for name, tok := range map[string]string{
		"empty": "", "garbage": "abc.def.ghi", "expired": expired, "wrong secret": otherSecret,
		"alg none": noneTok, "hs512": hs512Tok, "no exp": noExpTok, "no session": missingSessionTok,
	} {
		if _, err := Parse(secret, tok); err == nil {
			t.Errorf("%s: expected rejection", name)
		}
	}
}
