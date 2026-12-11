package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"example.com/api/internal/platform/authn"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	authTimeout    = 10 * time.Second
	writeTimeout   = 10 * time.Second
	pongTimeout    = 60 * time.Second
	pingInterval   = 25 * time.Second
	maxInboundSize = 4096
	sendBuffer     = 64
)

type client struct {
	userID    string
	sessionID string
	conn      *websocket.Conn
	send      chan []byte
	closeOnce sync.Once
	done      chan struct{}
}

func (c *client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

type inbound struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

// Gateway upgrades HTTP requests to WebSocket connections. Clients authenticate with their
// access token in the first message ({"type":"auth","token":"..."}) so tokens never appear
// in URLs or access logs.
type Gateway struct {
	hub           *Hub
	authenticator *authn.Authenticator
	upgrader      websocket.Upgrader
	onConnect     func(ctx context.Context, userID string)
}

func NewGateway(hub *Hub, authenticator *authn.Authenticator, allowedOrigins []string, onConnect func(ctx context.Context, userID string)) *Gateway {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[strings.TrimSpace(origin)] = struct{}{}
	}
	return &Gateway{
		hub:           hub,
		authenticator: authenticator,
		onConnect:     onConnect,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				// Native mobile clients send no Origin. Browsers must match ALLOWED_ORIGINS when it is set.
				if origin == "" || len(allowed) == 0 {
					return true
				}
				_, ok := allowed[origin]
				return ok
			},
		},
	}
}

func (g *Gateway) Handle(c *gin.Context) {
	conn, err := g.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(maxInboundSize)

	identity, ok := g.authenticate(conn)
	if !ok {
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(4401, "unauthorized"), time.Now().Add(writeTimeout))
		_ = conn.Close()
		return
	}

	cl := &client{
		userID:    identity.UserID,
		sessionID: identity.SessionID,
		conn:      conn,
		send:      make(chan []byte, sendBuffer),
		done:      make(chan struct{}),
	}
	g.hub.register(cl)
	defer g.hub.unregister(cl)

	if g.onConnect != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		g.onConnect(ctx, identity.UserID)
		cancel()
	}

	ready, _ := json.Marshal(Event{Type: "ready"})
	select {
	case cl.send <- ready:
	default:
	}

	go g.writePump(cl)
	g.readPump(cl)
}

func (g *Gateway) authenticate(conn *websocket.Conn) (authn.Identity, bool) {
	_ = conn.SetReadDeadline(time.Now().Add(authTimeout))
	var msg inbound
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "auth" {
		return authn.Identity{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	identity, err := g.authenticator.Verify(ctx, msg.Token)
	if err != nil {
		return authn.Identity{}, false
	}
	return identity, true
}

func (g *Gateway) readPump(c *client) {
	defer c.close()
	_ = c.conn.SetReadDeadline(time.Now().Add(pongTimeout))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongTimeout))
	})
	for {
		var msg inbound
		if err := c.conn.ReadJSON(&msg); err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(pongTimeout))
		if msg.Type == "ping" {
			pong, _ := json.Marshal(Event{Type: "pong"})
			select {
			case c.send <- pong:
			default:
			}
		}
	}
}

func (g *Gateway) writePump(c *client) {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		c.close()
	}()
	for {
		select {
		case <-c.done:
			return
		case payload := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			// Sessions can be revoked or expire while the socket is open: re-check on every ping.
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			active, err := g.authenticator.SessionActive(ctx, c.userID, c.sessionID)
			cancel()
			if err == nil && !active {
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
