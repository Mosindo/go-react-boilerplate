package realtime

import "testing"

func TestHubPublishesOnlyToTargetUser(t *testing.T) {
	hub := NewHub()
	a := hub.Register("a", "s1")
	b := hub.Register("b", "s2")

	hub.Publish("a", Event{Type: "ping"})
	select {
	case ev := <-a.Send:
		if ev.Type != "ping" {
			t.Fatalf("unexpected event %q", ev.Type)
		}
	default:
		t.Fatal("expected event for a")
	}
	select {
	case <-b.Send:
		t.Fatal("b must not receive a's events")
	default:
	}

	hub.Unregister(a)
	if hub.ConnectionCount("a") != 0 {
		t.Fatal("expected a to be unregistered")
	}
	if _, open := <-a.Send; open {
		t.Fatal("expected channel to be closed")
	}
}

func TestHubDropsSlowClients(t *testing.T) {
	hub := NewHub()
	c := hub.Register("slow", "s")
	for i := 0; i < clientBuffer+1; i++ {
		hub.Publish("slow", Event{Type: "x"})
	}
	if hub.ConnectionCount("slow") != 0 {
		t.Fatal("expected slow client to be disconnected")
	}
	hub.Unregister(c) // idempotent
}

func TestHubDisconnectsOnlyTargetSessions(t *testing.T) {
	hub := NewHub()
	keep := hub.Register("u", "keep")
	drop := hub.Register("u", "drop")
	hub.DisconnectSessions("u", []string{"drop"})
	if hub.ConnectionCount("u") != 1 {
		t.Fatalf("expected 1 connection left, got %d", hub.ConnectionCount("u"))
	}
	if _, open := <-drop.Send; open {
		t.Fatal("dropped session channel must be closed")
	}
	hub.Unregister(keep)
}
