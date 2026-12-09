package realtime

import (
	"encoding/json"
	"testing"
)

func TestHubPublishesToAllUserConnections(t *testing.T) {
	hub := NewHub()
	a1 := hub.Register("a")
	a2 := hub.Register("a")
	b := hub.Register("b")

	hub.Publish("a", Event{Type: EventMatchCreated, Data: map[string]string{"id": "m1"}})

	for _, c := range []*Client{a1, a2} {
		select {
		case raw := <-c.Messages():
			var ev Event
			if err := json.Unmarshal(raw, &ev); err != nil || ev.Type != EventMatchCreated {
				t.Fatalf("unexpected payload %s", raw)
			}
		default:
			t.Fatal("expected event for user a")
		}
	}
	select {
	case <-b.Messages():
		t.Fatal("user b must not receive user a events")
	default:
	}
}

func TestHubDropsSlowClients(t *testing.T) {
	hub := NewHub()
	c := hub.Register("a")
	for i := 0; i < clientBuffer+1; i++ {
		hub.Publish("a", Event{Type: "x"})
	}
	if hub.Connections("a") != 0 {
		t.Fatal("slow client should have been unregistered")
	}
	count := 0
	for range c.Messages() {
		count++
	}
	if count != clientBuffer {
		t.Fatalf("expected %d buffered events, got %d", clientBuffer, count)
	}
}
