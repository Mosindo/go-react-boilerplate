package realtime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestHubPublishesOnlyToTargetUser(t *testing.T) {
	h := NewHub()
	a := h.Register("a")
	b := h.Register("b")
	defer h.Unregister(a)
	defer h.Unregister(b)

	h.Publish("a", Event{Type: EventMessageCreated, Data: map[string]string{"x": "y"}})

	select {
	case raw := <-a.Send:
		var ev Event
		if err := json.Unmarshal(raw, &ev); err != nil {
			t.Fatal(err)
		}
		if ev.Type != EventMessageCreated {
			t.Fatalf("unexpected type %q", ev.Type)
		}
	case <-time.After(time.Second):
		t.Fatal("expected event for a")
	}
	select {
	case <-b.Send:
		t.Fatal("b must not receive a's event")
	default:
	}
}

func TestHubEvictsSlowConsumer(t *testing.T) {
	h := NewHub()
	c := h.Register("a")
	for i := 0; i < cap(c.Send)+1; i++ {
		h.Publish("a", Event{Type: "x"})
	}
	select {
	case <-c.Done():
	default:
		t.Fatal("expected slow consumer to be closed")
	}
}

func TestDisconnectUserClosesConnections(t *testing.T) {
	h := NewHub()
	c := h.Register("a")
	h.DisconnectUser("a")
	select {
	case <-c.Done():
	default:
		t.Fatal("expected connection to be closed")
	}
	if h.ConnectionCount("a") != 0 {
		t.Fatal("expected no remaining connections")
	}
}

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	tk := NewTickets(30 * time.Second)
	tk.now = func() time.Time { return now }

	ticket, err := tk.Issue("u1", "s1")
	if err != nil {
		t.Fatal(err)
	}
	if user, session, ok := tk.Redeem(ticket); !ok || user != "u1" || session != "s1" {
		t.Fatalf("expected redeem to succeed, got %q %q %v", user, session, ok)
	}
	if _, _, ok := tk.Redeem(ticket); ok {
		t.Fatal("ticket must be single-use")
	}

	expired, _ := tk.Issue("u1", "s1")
	now = now.Add(time.Minute)
	if _, _, ok := tk.Redeem(expired); ok {
		t.Fatal("expired ticket must be rejected")
	}
}
