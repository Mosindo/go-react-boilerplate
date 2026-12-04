package realtime

import (
	"encoding/json"
	"testing"
)

func TestHubPublishesOnlyToTargetUser(t *testing.T) {
	h := NewHub()
	a1 := NewClient("a", 4)
	a2 := NewClient("a", 4)
	b := NewClient("b", 4)
	h.Register(a1)
	h.Register(a2)
	h.Register(b)

	h.Publish("a", Event{Type: EventMessageCreated, Data: map[string]string{"x": "y"}})

	for _, c := range []*Client{a1, a2} {
		select {
		case raw := <-c.Messages():
			var evt Event
			if err := json.Unmarshal(raw, &evt); err != nil || evt.Type != EventMessageCreated {
				t.Fatalf("unexpected payload %s", raw)
			}
		default:
			t.Fatal("expected a message for user a")
		}
	}
	select {
	case <-b.Messages():
		t.Fatal("user b must not receive user a events")
	default:
	}
}

func TestHubDropsSlowClientsAndDisconnects(t *testing.T) {
	h := NewHub()
	c := NewClient("a", 1)
	h.Register(c)
	h.Publish("a", Event{Type: "x"})
	h.Publish("a", Event{Type: "y"}) // buffer full -> dropped
	if h.ConnectionCount("a") != 0 {
		t.Fatal("slow client should be unregistered")
	}

	d := NewClient("d", 1)
	h.Register(d)
	h.DisconnectUser("d")
	if _, open := <-d.Messages(); open {
		t.Fatal("channel should be closed after disconnect")
	}
	h.Unregister(d) // idempotent
}
