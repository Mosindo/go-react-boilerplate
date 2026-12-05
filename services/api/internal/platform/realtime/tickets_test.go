package realtime

import (
	"testing"
	"time"
)

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	store := NewTicketStore(30 * time.Second)
	value, err := store.Issue("u1")
	if err != nil {
		t.Fatal(err)
	}
	if user, ok := store.Redeem(value); !ok || user != "u1" {
		t.Fatal("expected first redeem to succeed")
	}
	if _, ok := store.Redeem(value); ok {
		t.Fatal("expected ticket to be single use")
	}

	expired, _ := store.Issue("u2")
	store.now = func() time.Time { return time.Now().Add(time.Minute) }
	if _, ok := store.Redeem(expired); ok {
		t.Fatal("expected expired ticket to be rejected")
	}
}
