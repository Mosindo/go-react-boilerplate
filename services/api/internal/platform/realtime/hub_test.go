package realtime

import (
	"testing"
	"time"
)

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	h := NewHub()
	ticket, err := h.IssueTicket("user-1")
	if err != nil {
		t.Fatal(err)
	}
	if userID, ok := h.redeem(ticket); !ok || userID != "user-1" {
		t.Fatalf("fresh ticket must be redeemable, got %q %v", userID, ok)
	}
	if _, ok := h.redeem(ticket); ok {
		t.Fatal("ticket must be single use")
	}

	expired, _ := h.IssueTicket("user-2")
	h.ticketMu.Lock()
	tk := h.tickets[expired]
	tk.expiresAt = time.Now().Add(-time.Second)
	h.tickets[expired] = tk
	h.ticketMu.Unlock()
	if _, ok := h.redeem(expired); ok {
		t.Fatal("expired ticket must be rejected")
	}
	if _, ok := h.redeem("forged"); ok {
		t.Fatal("unknown ticket must be rejected")
	}
}

func TestPublishReachesOnlyTheTargetUser(t *testing.T) {
	h := NewHub()
	a := &client{userID: "a", send: make(chan []byte, 1)}
	b := &client{userID: "b", send: make(chan []byte, 1)}
	h.register(a)
	h.register(b)
	h.Publish("a", Event{Type: "ping"})
	select {
	case msg := <-a.send:
		if string(msg) != `{"type":"ping"}` {
			t.Fatalf("unexpected payload %s", msg)
		}
	default:
		t.Fatal("user a should receive the event")
	}
	select {
	case <-b.send:
		t.Fatal("user b must not receive user a's events")
	default:
	}
	// A full buffer must not block the publisher.
	h.Publish("a", Event{Type: "one"})
	h.Publish("a", Event{Type: "two"})

	h.Disconnect("a")
	if _, open := <-a.send; open {
		// drain the buffered event, channel must then be closed
		if _, open := <-a.send; open {
			t.Fatal("disconnect must close the client channel")
		}
	}
	h.unregister(a) // must not panic after Disconnect
}

func TestConnectionCapPerUser(t *testing.T) {
	h := NewHub()
	for i := 0; i < maxConnPerUser; i++ {
		if !h.register(&client{userID: "u", send: make(chan []byte, 1)}) {
			t.Fatalf("connection %d should be accepted", i)
		}
	}
	if h.register(&client{userID: "u", send: make(chan []byte, 1)}) {
		t.Fatal("connections above the cap must be refused")
	}
}
