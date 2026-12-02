package realtime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	h := NewHub()
	now := time.Unix(1000, 0)
	h.now = func() time.Time { return now }

	tk, _, err := h.IssueTicket("u1")
	if err != nil {
		t.Fatal(err)
	}
	if uid, ok := h.RedeemTicket(tk); !ok || uid != "u1" {
		t.Fatalf("expected ticket to redeem for u1")
	}
	if _, ok := h.RedeemTicket(tk); ok {
		t.Fatalf("ticket must be single use")
	}

	tk2, _, _ := h.IssueTicket("u1")
	now = now.Add(2 * time.Minute)
	if _, ok := h.RedeemTicket(tk2); ok {
		t.Fatalf("expired ticket must be rejected")
	}
}

func TestPublishOnlyReachesTargetUser(t *testing.T) {
	h := NewHub()
	a := h.Register("a")
	b := h.Register("b")
	h.Publish("a", Event{Type: "ping", Data: map[string]string{"x": "y"}})

	select {
	case msg := <-a.Send():
		var ev Event
		if err := json.Unmarshal(msg, &ev); err != nil || ev.Type != "ping" {
			t.Fatalf("unexpected payload %s", msg)
		}
	default:
		t.Fatalf("expected event for a")
	}
	select {
	case msg := <-b.Send():
		t.Fatalf("b must not receive a's events: %s", msg)
	default:
	}

	h.Unregister(a)
	if h.ConnectedCount("a") != 0 {
		t.Fatalf("expected a to be unregistered")
	}
	if _, ok := <-a.Send(); ok {
		t.Fatalf("channel should be closed after unregister")
	}
}
