package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	authTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	pongWait          = 60 * time.Second
	pingInterval      = 25 * time.Second
	revalidateEvery   = 5 * time.Minute
	maxIncomingBytes  = 4096
	closeUnauthorized = 4401
)

type Handler struct {
	service  *Service
	upgrader websocket.Upgrader
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Authentication is carried by the first message (bearer token),
			// never by ambient cookies, so cross-site WebSocket hijacking is not
			// possible; any origin (including native apps without one) is fine.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

// Connect upgrades to WebSocket. Protocol:
//
//	client -> {"type":"auth","token":"<access token>"}   (within 10s)
//	server -> {"type":"ready"}
//	server -> {"type":"message.created"|"conversation.read"|"match.created"|"match.removed"|"notification.created","data":{...}}
//
// The token is sent in a message rather than the URL so it never ends up in
// access logs.
func (h *Handler) Connect(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(maxIncomingBytes)

	_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
	var hello ClientMessage
	if err := conn.ReadJSON(&hello); err != nil || hello.Type != "auth" {
		closeWith(conn, closeUnauthorized, "auth required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	identity, err := h.service.Authenticate(ctx, hello.Token)
	cancel()
	if err != nil {
		closeWith(conn, closeUnauthorized, "unauthorized")
		return
	}
	c.Set("userID", identity.UserID)

	client, ok := h.service.Join(identity.UserID)
	if !ok {
		closeWith(conn, websocket.ClosePolicyViolation, "too many connections")
		return
	}
	defer h.service.Leave(client)

	if err := writeJSON(conn, map[string]string{"type": "ready"}); err != nil {
		return
	}

	// Reader: only keeps the connection alive (pongs, close frames).
	readerDone := make(chan struct{})
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(pongWait)) })
	go func() {
		defer close(readerDone)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
			_ = conn.SetReadDeadline(time.Now().Add(pongWait))
		}
	}()

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	revalidate := time.NewTicker(revalidateEvery)
	defer revalidate.Stop()

	for {
		select {
		case payload, open := <-client.Messages():
			if !open {
				closeWith(conn, websocket.CloseNormalClosure, "session ended")
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ping.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-revalidate.C:
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			valid := h.service.StillValid(ctx, identity)
			cancel()
			if !valid {
				closeWith(conn, closeUnauthorized, "session expired")
				return
			}
		case <-readerDone:
			return
		}
	}
}

func writeJSON(conn *websocket.Conn, v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	return conn.WriteMessage(websocket.TextMessage, payload)
}

func closeWith(conn *websocket.Conn, code int, reason string) {
	_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(time.Second))
}
