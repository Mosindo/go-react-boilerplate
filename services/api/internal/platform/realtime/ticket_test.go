package realtime

import (
	"testing"
	"time"
)

func TestTicketsIssueConsume(t *testing.T) {
	now := time.Now()
	tk := NewTickets([]byte("0123456789abcdef0123456789abcdef"))
	tk.now = func() time.Time { return now }

	ticket, _, err := tk.Issue("user-1", "session-1")
	if err != nil {
		t.Fatal(err)
	}
	userID, sessionID, err := tk.Consume(ticket)
	if err != nil || userID != "user-1" || sessionID != "session-1" {
		t.Fatalf("unexpected consume result %q %q %v", userID, sessionID, err)
	}
	if _, _, err := tk.Consume(ticket); err == nil {
		t.Fatal("tickets must be single use")
	}

	other, _, _ := tk.Issue("user-1", "session-1")
	if _, _, err := tk.Consume(other[:len(other)-2] + "xx"); err == nil {
		t.Fatal("forged ticket must be rejected")
	}
	if _, _, err := NewTickets([]byte("another-secret-another-secret-123")).Consume(other); err == nil {
		t.Fatal("ticket signed with another secret must be rejected")
	}
	tk.now = func() time.Time { return now.Add(TicketTTL + time.Second) }
	if _, _, err := tk.Consume(other); err == nil {
		t.Fatal("expired ticket must be rejected")
	}
}

func TestBrokerLocalDelivery(t *testing.T) {
	b := NewBroker(nil)
	c := &client{userID: "u1", send: make(chan []byte, 4), done: make(chan struct{})}
	b.hub.add(c)
	b.Publish(t.Context(), []string{"u1", "u2"}, "message.created", map[string]string{"id": "m1"})
	select {
	case frame := <-c.send:
		if string(frame) != `{"type":"message.created","data":{"id":"m1"}}` {
			t.Fatalf("unexpected frame %s", frame)
		}
	default:
		t.Fatal("expected a frame")
	}
	b.DisconnectUser(t.Context(), "u1")
	select {
	case <-c.done:
	default:
		t.Fatal("expected client to be closed")
	}
}
