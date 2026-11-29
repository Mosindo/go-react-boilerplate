package realtime

import (
	"encoding/json"
	"net/http"
	"sync"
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

type authMessage struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// Handler upgrades GET /ws. Authentication happens with the first frame
// ({"type":"auth","token":"<access token>"}) instead of a query string so the
// token never lands in proxy or access logs. Because auth is token based (no
// cookies), cross-site WebSocket hijacking is not possible and any Origin is
// accepted.
func Handler(hub *Hub, jwtSecret []byte, sessions middleware.SessionChecker) gin.HandlerFunc {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 4096,
		CheckOrigin:     func(*http.Request) bool { return true },
	}

	return func(c *gin.Context) {
		raw, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		raw.SetReadLimit(maxInbound)
		conn := &wsConn{conn: raw}

		_ = raw.SetReadDeadline(time.Now().Add(authTimeout))
		var auth authMessage
		if err := raw.ReadJSON(&auth); err != nil || auth.Type != "auth" {
			conn.closeWith(websocket.ClosePolicyViolation, "auth required")
			return
		}
		claims, err := middleware.Authenticate(c.Request.Context(), jwtSecret, sessions, auth.Token)
		if err != nil {
			conn.closeWith(4401, "invalid token")
			return
		}

		var once sync.Once
		done := make(chan struct{})
		cl := &client{userID: claims.UserID, send: make(chan Event, clientBuffer)}
		cl.close = func(reason string) {
			once.Do(func() {
				close(done)
				// Never block the publisher: a stalled write may hold the
				// connection mutex for up to writeTimeout.
				go conn.closeWith(websocket.CloseNormalClosure, reason)
			})
		}
		hub.register(cl)
		defer func() {
			hub.unregister(cl)
			cl.close("bye")
		}()

		go writePump(conn, cl, done)

		if err := conn.writeJSON(Event{Type: "ready"}); err != nil {
			return
		}

		_ = raw.SetReadDeadline(time.Now().Add(pongTimeout))
		raw.SetPongHandler(func(string) error {
			return raw.SetReadDeadline(time.Now().Add(pongTimeout))
		})
		for {
			// Clients do not send commands; reads only drive ping/pong and close.
			if _, _, err := raw.ReadMessage(); err != nil {
				return
			}
		}
	}
}

// wsConn serialises writes: gorilla/websocket allows one concurrent writer.
type wsConn struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (w *wsConn) writeJSON(event Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	_ = w.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	return w.conn.WriteMessage(websocket.TextMessage, payload)
}

func (w *wsConn) ping() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeTimeout))
}

func (w *wsConn) closeWith(code int, reason string) {
	// Best effort close frame with a short deadline, then drop the socket.
	if !w.mu.TryLock() {
		_ = w.conn.Close()
		return
	}
	_ = w.conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(time.Second))
	w.mu.Unlock()
	_ = w.conn.Close()
}

func writePump(conn *wsConn, cl *client, done <-chan struct{}) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case event := <-cl.send:
			if err := conn.writeJSON(event); err != nil {
				cl.close("write failed")
				return
			}
		case <-ticker.C:
			if err := conn.ping(); err != nil {
				cl.close("ping failed")
				return
			}
		}
	}
}
