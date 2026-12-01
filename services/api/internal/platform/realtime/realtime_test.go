package realtime

import (
	"testing"
	"time"
)

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	s := NewTicketStore()
	now := time.Now()
	s.now = func() time.Time { return now }
	tk, err := s.Issue("u1")
	if err != nil {
		t.Fatal(err)
	}
	if user, ok := s.Redeem(tk); !ok || user != "u1" {
		t.Fatal("ticket should redeem once")
	}
	if _, ok := s.Redeem(tk); ok {
		t.Fatal("ticket must be single-use")
	}
	tk2, _ := s.Issue("u2")
	now = now.Add(time.Minute)
	if _, ok := s.Redeem(tk2); ok {
		t.Fatal("expired ticket must be refused")
	}
}

func TestHubPublishDeliversToUserOnly(t *testing.T) {
	h := NewHub()
	a := h.register("a")
	b := h.register("b")
	h.Publish("a", "message.created", map[string]string{"id": "1"})
	select {
	case msg := <-a.send:
		if string(msg) != `{"type":"message.created","data":{"id":"1"}}` {
			t.Fatalf("unexpected payload %s", msg)
		}
	default:
		t.Fatal("a should receive the event")
	}
	select {
	case <-b.send:
		t.Fatal("b must not receive a's events")
	default:
	}
	h.Disconnect("a")
	if h.ConnectionCount("a") != 0 {
		t.Fatal("disconnect should drop connections")
	}
	h.unregister(b)
}
