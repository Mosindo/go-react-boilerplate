package realtime

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

func newTestServer(t *testing.T) (*Hub, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	hub := NewHub(func(token string) (Identity, error) {
		if token == "good" {
			return Identity{UserID: "user-1", SessionID: "session-1", ExpiresAt: time.Now().Add(time.Minute)}, nil
		}
		if token == "unchecked" {
			return Identity{}, ErrUnavailable
		}
		return Identity{}, errors.New("bad token")
	}, nil)
	r := gin.New()
	r.GET("/ws", hub.Handler())
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return hub, "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws"
}

func TestHubAuthAndPublish(t *testing.T) {
	hub, url := newTestServer(t)
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": "good"}); err != nil {
		t.Fatal(err)
	}
	var evt Event
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := conn.ReadJSON(&evt); err != nil || evt.Type != "ready" {
		t.Fatalf("expected ready, got %+v %v", evt, err)
	}

	hub.Publish("user-2", Event{Type: "ignored"})
	hub.Publish("user-1", Event{Type: "message.new", Data: map[string]string{"id": "m1"}})
	if err := conn.ReadJSON(&evt); err != nil || evt.Type != "message.new" {
		t.Fatalf("expected message.new, got %+v %v", evt, err)
	}
	if hub.ConnectionCount("user-1") != 1 {
		t.Fatalf("expected one connection")
	}

	if err := conn.WriteJSON(map[string]string{"type": "ping"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.ReadJSON(&evt); err != nil || evt.Type != "pong" {
		t.Fatalf("expected pong, got %+v %v", evt, err)
	}

	hub.Disconnect("user-1")
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("expected connection to be closed")
	}
}

func TestHubRejectsAuth(t *testing.T) {
	for token, code := range map[string]int{
		"nope":      4001,
		"unchecked": websocket.CloseInternalServerErr,
	} {
		_, url := newTestServer(t)
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		_ = conn.WriteJSON(map[string]string{"type": "auth", "token": token})
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, _, err = conn.ReadMessage()
		conn.Close()
		var closeErr *websocket.CloseError
		if !errors.As(err, &closeErr) || closeErr.Code != code {
			t.Fatalf("%s: expected close %d, got %v", token, code, err)
		}
	}
}

func TestHubDisconnectOtherSessionsKeepsTheCurrentOne(t *testing.T) {
	hub := NewHub(nil, nil)
	current := &client{userID: "u", sessionID: "current", send: make(chan []byte, 1), done: make(chan struct{})}
	other := &client{userID: "u", sessionID: "other", send: make(chan []byte, 1), done: make(chan struct{})}
	hub.register(current)
	hub.register(other)
	hub.DisconnectOtherSessions("u", "current")
	select {
	case <-other.done:
	default:
		t.Fatal("the other session should be closed")
	}
	select {
	case <-current.done:
		t.Fatal("the current session must stay open")
	default:
	}
}

func TestHubDropsOldestConnectionBeyondLimit(t *testing.T) {
	hub := NewHub(nil, nil)
	clients := make([]*client, maxConnectionsPerUser+1)
	for i := range clients {
		clients[i] = &client{userID: "u", send: make(chan []byte, 1), done: make(chan struct{})}
		hub.register(clients[i])
	}
	if n := hub.ConnectionCount("u"); n != maxConnectionsPerUser {
		t.Fatalf("expected %d connections, got %d", maxConnectionsPerUser, n)
	}
	select {
	case <-clients[0].done:
	default:
		t.Fatal("the oldest connection should be closed")
	}
	select {
	case <-clients[1].done:
		t.Fatal("other connections must stay open")
	default:
	}
}
