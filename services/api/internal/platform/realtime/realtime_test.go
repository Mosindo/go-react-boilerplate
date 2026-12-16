package realtime

import "testing"

func TestHubDeliversToSubscribedUsersOnly(t *testing.T) {
	hub := NewHub()
	alice, unsubscribeAlice := hub.Subscribe("alice")
	defer unsubscribeAlice()
	bob, unsubscribeBob := hub.Subscribe("bob")
	defer unsubscribeBob()

	hub.deliver([]string{"alice"}, []byte(`{"type":"ping"}`))

	select {
	case frame := <-alice.Send:
		if string(frame) != `{"type":"ping"}` {
			t.Fatalf("unexpected frame %s", frame)
		}
	default:
		t.Fatal("alice should receive the frame")
	}
	select {
	case <-bob.Send:
		t.Fatal("bob must not receive alice's events")
	default:
	}
}

func TestHubDropsSlowConsumers(t *testing.T) {
	hub := NewHub()
	client, unsubscribe := hub.Subscribe("slow")
	defer unsubscribe()
	for i := 0; i < clientBuffer+1; i++ {
		hub.deliver([]string{"slow"}, []byte("x"))
	}
	select {
	case <-client.Done():
	default:
		t.Fatal("slow consumer should be disconnected")
	}
}
