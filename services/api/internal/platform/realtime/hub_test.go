package realtime

import (
	"testing"
	"time"
)

func TestTicketsAreSingleUseAndExpire(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	tk := NewTickets(30 * time.Second)
	tk.now = func() time.Time { return now }

	id, err := tk.Issue("u1", "s1")
	if err != nil {
		t.Fatal(err)
	}
	if u, s, ok := tk.Consume(id); !ok || u != "u1" || s != "s1" {
		t.Fatal("ticket should be valid once")
	}
	if _, _, ok := tk.Consume(id); ok {
		t.Fatal("ticket must be single use")
	}

	id2, _ := tk.Issue("u1", "s1")
	now = now.Add(31 * time.Second)
	if _, _, ok := tk.Consume(id2); ok {
		t.Fatal("expired ticket must be rejected")
	}
}

func TestHubPublishesToUserConnections(t *testing.T) {
	h := NewHub()
	a := h.register("a")
	b := h.register("b")
	h.Publish("a", Event{Type: "ping", Data: 1})
	select {
	case msg := <-a.send:
		if string(msg) != `{"type":"ping","data":1}` {
			t.Fatalf("unexpected payload %s", msg)
		}
	default:
		t.Fatal("expected event for a")
	}
	select {
	case <-b.send:
		t.Fatal("b must not receive a's events")
	default:
	}
	h.unregister("a", a)
	h.Publish("a", Event{Type: "ping"})
}
