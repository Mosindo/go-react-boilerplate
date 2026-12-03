package realtime

import (
	"encoding/json"
	"testing"
)

func TestHubPublishTargetsOnlyRecipient(t *testing.T) {
	h := NewHub()
	alice := &client{userID: "alice", send: make(chan []byte, 1)}
	bob := &client{userID: "bob", send: make(chan []byte, 1)}
	h.register(alice)
	h.register(bob)

	h.Publish("alice", Event{Type: "message.created", Data: map[string]string{"id": "1"}})

	select {
	case payload := <-alice.send:
		var ev Event
		if err := json.Unmarshal(payload, &ev); err != nil || ev.Type != "message.created" {
			t.Fatalf("unexpected payload %s", payload)
		}
	default:
		t.Fatal("alice should have received the event")
	}
	select {
	case <-bob.send:
		t.Fatal("bob must not receive alice's events")
	default:
	}

	// A full queue must not block the publisher.
	h.Publish("alice", Event{Type: "a"})
	h.Publish("alice", Event{Type: "b"})

	h.Disconnect("alice")
	if h.Connections("alice") != 0 {
		t.Fatal("alice should be disconnected")
	}
	h.Publish("alice", Event{Type: "after-disconnect"})
	h.unregister(alice)
}
