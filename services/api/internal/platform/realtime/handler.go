package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	authTimeout  = 10 * time.Second
	writeTimeout = 10 * time.Second
	pongTimeout  = 60 * time.Second
	pingInterval = 25 * time.Second
	maxInbound   = 4096
)

type authFrame struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// Handler upgrades GET /ws. The client must send {"type":"auth","token":...}
// as its first frame; the access token is never put in the URL (and thus
// never in proxy/access logs). Because authentication does not rely on
// ambient credentials (cookies), cross-site WebSocket hijacking is not
// possible and any Origin may connect.
func Handler(h *Hub, jwtSecret []byte, sessions middleware.SessionValidator) gin.HandlerFunc {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 4096,
		CheckOrigin:     func(*http.Request) bool { return true },
	}

	return func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		conn.SetReadLimit(maxInbound)

		claims, ok := authenticate(c.Request.Context(), conn, jwtSecret, sessions)
		if !ok {
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(4401, "unauthorized"), time.Now().Add(time.Second))
			conn.Close()
			return
		}

		cl := &client{userID: claims.UserID, sessionID: claims.SessionID, send: make(chan []byte, 32)}
		h.register(cl)
		ready, _ := json.Marshal(Event{Type: "ready", At: time.Now().UTC().Format(time.RFC3339Nano)})
		cl.send <- ready

		go writePump(conn, cl)
		readPump(conn, h, cl)
	}
}

func authenticate(ctx context.Context, conn *websocket.Conn, secret []byte, sessions middleware.SessionValidator) (middleware.AccessClaims, bool) {
	_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
	var frame authFrame
	if err := conn.ReadJSON(&frame); err != nil || frame.Type != "auth" {
		return middleware.AccessClaims{}, false
	}
	claims, err := middleware.ParseAccessToken(secret, frame.Token)
	if err != nil {
		return middleware.AccessClaims{}, false
	}
	if sessions != nil {
		active, err := sessions.SessionActive(ctx, claims.SessionID, claims.UserID)
		if err != nil || !active {
			return middleware.AccessClaims{}, false
		}
	}
	return claims, true
}

// readPump discards client frames (the channel is server→client only) and
// keeps the connection alive through pong handling.
func readPump(conn *websocket.Conn, h *Hub, cl *client) {
	defer func() {
		h.unregister(cl)
		conn.Close()
	}()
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

func writePump(conn *websocket.Conn, cl *client) {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()
	for {
		select {
		case msg, ok := <-cl.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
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
