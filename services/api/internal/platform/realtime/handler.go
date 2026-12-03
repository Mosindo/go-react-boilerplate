package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"example.com/api/internal/platform/authn"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	authTimeout   = 10 * time.Second
	writeTimeout  = 10 * time.Second
	pongTimeout   = 60 * time.Second
	pingInterval  = 25 * time.Second
	maxReadBytes  = 4096
	sendQueueSize = 32
)

type authMessage struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// Authentication happens through the first frame instead of the URL or
// cookies: tokens never end up in access logs, and since no ambient
// credential is used, cross-site WebSocket hijacking is not possible, so any
// origin may open the socket.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(*http.Request) bool { return true },
}

// Handler upgrades GET /ws. Protocol:
//
//	client -> {"type":"auth","token":"<access token>"}
//	server -> {"type":"ready"}
//	server -> {"type":"message.created"|"match.created"|..., "data":{...}}
func Handler(hub *Hub, verifier *authn.Verifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		conn.SetReadLimit(maxReadBytes)

		claims, ok := authenticate(c.Request.Context(), conn, verifier)
		if !ok {
			_ = conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4401, "unauthorized"), time.Now().Add(writeTimeout))
			_ = conn.Close()
			return
		}

		cl := &client{userID: claims.UserID, sessionID: claims.SessionID, send: make(chan []byte, sendQueueSize)}
		ready, _ := json.Marshal(Event{Type: "ready", Data: gin.H{}})
		cl.send <- ready
		hub.register(cl)

		// The socket never outlives its access token: the client refreshes and reconnects.
		var expires time.Time
		if claims.ExpiresAt != nil {
			expires = claims.ExpiresAt.Time
		}
		go writePump(conn, cl, expires)
		readPump(conn)
		hub.unregister(cl)
	}
}

func authenticate(ctx context.Context, conn *websocket.Conn, verifier *authn.Verifier) (authn.Claims, bool) {
	_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
	var msg authMessage
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "auth" || msg.Token == "" {
		return authn.Claims{}, false
	}
	claims, err := verifier.Verify(ctx, msg.Token)
	if err != nil {
		return authn.Claims{}, false
	}
	return claims, true
}

// readPump only keeps the connection alive and detects disconnects; clients
// send data through the REST API.
func readPump(conn *websocket.Conn) {
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
	}
}

func writePump(conn *websocket.Conn, cl *client, expires time.Time) {
	ticker := time.NewTicker(pingInterval)
	var expiry <-chan time.Time
	if !expires.IsZero() {
		timer := time.NewTimer(time.Until(expires))
		defer timer.Stop()
		expiry = timer.C
	}
	defer func() {
		ticker.Stop()
		_ = conn.Close()
	}()
	for {
		select {
		case <-expiry:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(4401, "token expired"))
			return
		case payload, ok := <-cl.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(4401, "session ended"))
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
