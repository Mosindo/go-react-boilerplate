package realtime

import (
	"sync"
	"testing"
)

type fakeClient struct {
	mu     sync.Mutex
	closed []string
}

func newClient(userID string, buffer int) (*client, *fakeClient) {
	f := &fakeClient{}
	c := &client{userID: userID, send: make(chan Event, buffer)}
	c.close = func(reason string) {
		f.mu.Lock()
		f.closed = append(f.closed, reason)
		f.mu.Unlock()
	}
	return c, f
}

func (f *fakeClient) closedWith() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.closed...)
}

func TestHubDeliversOnlyToTargetUser(t *testing.T) {
	hub := NewHub()
	a, _ := newClient("a", 4)
	b, _ := newClient("b", 4)
	hub.register(a)
	hub.register(b)

	hub.Publish("a", Event{Type: EventMessageCreated})
	if len(a.send) != 1 || len(b.send) != 0 {
		t.Fatalf("event must only reach user a (a=%d, b=%d)", len(a.send), len(b.send))
	}
}

func TestHubEvictsOldestBeyondLimit(t *testing.T) {
	hub := NewHub()
	var fakes []*fakeClient
	for i := 0; i < maxClientsPerUser+1; i++ {
		c, f := newClient("u", 1)
		fakes = append(fakes, f)
		hub.register(c)
	}
	if got := hub.ConnectionCount("u"); got != maxClientsPerUser {
		t.Fatalf("expected %d connections, got %d", maxClientsPerUser, got)
	}
	evicted := 0
	for _, f := range fakes {
		evicted += len(f.closedWith())
	}
	if evicted != 1 {
		t.Fatalf("expected exactly one evicted connection, got %d", evicted)
	}
}

func TestHubDropsSlowConsumers(t *testing.T) {
	hub := NewHub()
	c, f := newClient("u", 1)
	hub.register(c)
	hub.Publish("u", Event{Type: "one"})
	hub.Publish("u", Event{Type: "two"}) // buffer full -> dropped
	if hub.ConnectionCount("u") != 0 {
		t.Fatal("slow consumer must be unregistered")
	}
	if reasons := f.closedWith(); len(reasons) != 1 || reasons[0] != closeReasonSlow {
		t.Fatalf("unexpected close reasons %v", reasons)
	}
}

func TestHubDisconnectUser(t *testing.T) {
	hub := NewHub()
	c1, f1 := newClient("u", 1)
	c2, f2 := newClient("u", 1)
	hub.register(c1)
	hub.register(c2)
	hub.DisconnectUser("u")
	if hub.ConnectionCount("u") != 0 || len(f1.closedWith()) != 1 || len(f2.closedWith()) != 1 {
		t.Fatal("all connections of the user must be closed")
	}
	hub.Publish("u", Event{Type: "after"}) // must not panic
}
