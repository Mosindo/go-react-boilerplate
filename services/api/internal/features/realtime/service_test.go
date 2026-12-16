package realtime

import (
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestTicketRoundTripAndScope(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	svc := NewService(secret)
	ticket, err := svc.IssueTicket("user-1", "session-1")
	if err != nil {
		t.Fatal(err)
	}
	uid, sid, err := svc.VerifyTicket(ticket)
	if err != nil || uid != "user-1" || sid != "session-1" {
		t.Fatalf("unexpected %s %s %v", uid, sid, err)
	}

	// An access token (no realtime audience) must not open a socket.
	access, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "user-1", "sid": "session-1", "exp": 9999999999}).SignedString(secret)
	if _, _, err := svc.VerifyTicket(access); err == nil {
		t.Fatal("access tokens must be rejected as tickets")
	}
	if _, _, err := NewService([]byte("another-secret-another-secret-xx")).VerifyTicket(ticket); err == nil {
		t.Fatal("tickets signed with another key must be rejected")
	}
}
