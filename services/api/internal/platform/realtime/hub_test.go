package realtime

import (
	"encoding/json"
	"testing"
	"time"
)

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	h := NewHub()
	now := time.Now()
	h.now = func() time.Time { return now }

	tk, _, err := h.IssueTicket("u1")
	if err != nil {
		t.Fatal(err)
	}
	if uid, ok := h.RedeemTicket(tk); !ok || uid != "u1" {
		t.Fatalf("expected ticket to redeem for u1, got %q %v", uid, ok)
	}
	if _, ok := h.RedeemTicket(tk); ok {
		t.Fatal("ticket must be single-use")
	}

	tk2, _, _ := h.IssueTicket("u2")
	now = now.Add(ticketTTL + time.Second)
	if _, ok := h.RedeemTicket(tk2); ok {
		t.Fatal("expired ticket must be rejected")
	}
}

func TestPublishReachesOnlyTargetUser(t *testing.T) {
	h := NewHub()
	a := h.register("a")
	b := h.register("b")

	h.Publish("a", Event{Type: "ping", Data: map[string]int{"n": 1}})

	select {
	case msg := <-a.send:
		var ev struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(msg, &ev); err != nil || ev.Type != "ping" {
			t.Fatalf("unexpected payload %s", msg)
		}
	default:
		t.Fatal("expected event for user a")
	}
	select {
	case <-b.send:
		t.Fatal("user b must not receive user a events")
	default:
	}

	h.Disconnect("a")
	if _, ok := <-a.send; ok {
		t.Fatal("expected channel closed after disconnect")
	}
	h.unregister(b)
}
