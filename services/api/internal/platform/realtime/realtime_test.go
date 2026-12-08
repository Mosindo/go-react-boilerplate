package realtime

import (
	"testing"
	"time"
)

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	tk := NewTickets(30 * time.Second)
	now := time.Now()
	tk.now = func() time.Time { return now }
	raw, err := tk.Issue("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if uid, ok := tk.Redeem(raw); !ok || uid != "user-1" {
		t.Fatal("expected redeem to succeed")
	}
	if _, ok := tk.Redeem(raw); ok {
		t.Fatal("ticket must be single use")
	}
	raw2, _ := tk.Issue("user-1")
	now = now.Add(31 * time.Second)
	if _, ok := tk.Redeem(raw2); ok {
		t.Fatal("expired ticket must be rejected")
	}
}

func TestHubPublishesOnlyToTargetUser(t *testing.T) {
	h := NewHub()
	a := h.Subscribe("a")
	b := h.Subscribe("b")
	h.Publish("a", Event{Type: "ping"})
	select {
	case msg := <-a.Send:
		if string(msg) != `{"type":"ping"}` {
			t.Fatalf("unexpected payload %s", msg)
		}
	default:
		t.Fatal("expected message for a")
	}
	select {
	case <-b.Send:
		t.Fatal("b must not receive a's events")
	default:
	}
	h.DisconnectUser("a")
	select {
	case <-a.Done():
	default:
		t.Fatal("expected a to be disconnected")
	}
	h.Unsubscribe("a", a)
	h.Unsubscribe("b", b)
	if h.ConnectedCount("a") != 0 || h.ConnectedCount("b") != 0 {
		t.Fatal("expected no connections")
	}
}
