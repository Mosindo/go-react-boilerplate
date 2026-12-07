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
	hub := NewHub(func(token string) (string, time.Time, error) {
		if token == "good" {
			return "user-1", time.Now().Add(time.Hour), nil
		}
		return "", time.Time{}, errors.New("bad token")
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
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.WriteJSON(map[string]string{"type": "auth", "token": "good"}); err != nil {
		t.Fatal(err)
	}
	var ready map[string]any
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := conn.ReadJSON(&ready); err != nil || ready["type"] != "ready" {
		t.Fatalf("expected ready, got %v %v", ready, err)
	}
	if !hub.IsOnline("user-1") {
		t.Fatal("user should be online")
	}
	hub.Publish("user-2", Event{"type": "message", "n": 0}) // not delivered to user-1
	hub.Publish("user-1", Event{"type": "message", "n": 1})
	var ev map[string]any
	if err := conn.ReadJSON(&ev); err != nil || ev["type"] != "message" || ev["n"] != float64(1) {
		t.Fatalf("unexpected event %v %v", ev, err)
	}
}

func TestHubRejectsBadToken(t *testing.T) {
	_, url := newTestServer(t)
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.WriteJSON(map[string]string{"type": "auth", "token": "bad"})
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, _, err = conn.ReadMessage()
	var ce *websocket.CloseError
	if !errors.As(err, &ce) || ce.Code != 4401 {
		t.Fatalf("expected close 4401, got %v", err)
	}
}
