package realtime

import "testing"

func TestHubDisconnectBySession(t *testing.T) {
	h := NewHub()
	a1 := &client{userID: "u1", sessionID: "s1", send: make(chan []byte, 4)}
	a2 := &client{userID: "u1", sessionID: "s2", send: make(chan []byte, 4)}
	b := &client{userID: "u2", sessionID: "s3", send: make(chan []byte, 4)}
	for _, c := range []*client{a1, a2, b} {
		h.register(c)
	}

	h.DisconnectSession("s1")
	if h.ConnectionCount("u1") != 1 {
		t.Fatalf("expected 1 connection left for u1, got %d", h.ConnectionCount("u1"))
	}
	if _, open := <-a1.send; open {
		t.Fatal("disconnected client channel must be closed")
	}

	h.register(a1Again())
	h.DisconnectOtherSessions("u1", "s2")
	if h.ConnectionCount("u1") != 1 || h.ConnectionCount("u2") != 1 {
		t.Fatal("only u1's other sessions must be closed")
	}

	h.Publish("u2", "ping", nil)
	if len(b.send) != 1 {
		t.Fatal("publish must reach the user's connection")
	}

	// Unregistering an already disconnected client must not panic.
	h.unregister(a1)
	h.Disconnect("u1")
	h.unregister(a2)
	if h.ConnectionCount("u1") != 0 {
		t.Fatal("all u1 connections must be gone")
	}
}

func a1Again() *client {
	return &client{userID: "u1", sessionID: "s9", send: make(chan []byte, 4)}
}
