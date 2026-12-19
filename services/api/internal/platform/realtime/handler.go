package realtime

import (
	"net/http"
	"sync"
	"time"

	"example.com/api/internal/platform/authtoken"
	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	ticketTTL  = 60 * time.Second
	writeWait  = 10 * time.Second
	pongWait   = 70 * time.Second
	pingPeriod = 30 * time.Second
)

type Handler struct {
	hub      *Hub
	secret   []byte
	sessions middleware.SessionChecker
	upgrader websocket.Upgrader
}

func NewHandler(hub *Hub, secret []byte, sessions middleware.SessionChecker, allowedOrigins []string) *Handler {
	allowed := map[string]bool{}
	for _, o := range allowedOrigins {
		allowed[o] = true
	}
	return &Handler{
		hub:      hub,
		secret:   secret,
		sessions: sessions,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Authentication relies on a short-lived ticket obtained with a bearer
			// token (never cookies), so cross-site socket hijacking is not possible.
			// Browsers are additionally restricted to ALLOWED_ORIGINS when set.
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				return origin == "" || len(allowed) == 0 || allowed[origin]
			},
		},
	}
}

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	r.POST("/realtime/ticket", requireUser, h.Ticket)
	r.GET("/realtime", h.Connect)
}

type TicketResponse struct {
	Ticket    string `json:"ticket"`
	ExpiresIn int    `json:"expiresIn"`
}

func (h *Handler) Ticket(c *gin.Context) {
	ticket, err := authtoken.Issue(h.secret, httpx.UserID(c), c.GetString(httpx.ContextSessionID), authtoken.PurposeRealtime, ticketTTL, time.Now())
	if err != nil {
		httpx.Fail(c, "realtime.ticket", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, TicketResponse{Ticket: ticket, ExpiresIn: int(ticketTTL.Seconds())})
}

func (h *Handler) Connect(c *gin.Context) {
	claims, err := authtoken.Parse(h.secret, c.Query("ticket"), authtoken.PurposeRealtime)
	if err != nil {
		httpx.Error(c, http.StatusUnauthorized, "unauthorized", "invalid ticket")
		return
	}
	active, err := h.sessions.IsSessionActive(c.Request.Context(), claims.SessionID, claims.UserID)
	if err != nil || !active {
		httpx.Error(c, http.StatusUnauthorized, "unauthorized", "session expired")
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	cl := &client{userID: claims.UserID, conn: conn, send: make(chan []byte, clientSendQueue), done: make(chan struct{})}
	h.hub.register(cl)
	go cl.writeLoop()
	cl.readLoop()
	h.hub.unregister(cl)
	cl.close()
}

type client struct {
	userID    string
	conn      *websocket.Conn
	send      chan []byte
	done      chan struct{}
	closeOnce sync.Once
}

func (c *client) enqueue(msg []byte) {
	select {
	case <-c.done:
	case c.send <- msg:
	default:
		// Slow consumer: drop the connection, the client resyncs on reconnect.
		c.close()
	}
}

func (c *client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

func (c *client) readLoop() {
	c.conn.SetReadLimit(1024)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		// Clients do not send commands; reading keeps pong/close handling alive.
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	}
}

func (c *client) writeLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case msg := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				c.close()
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				c.close()
				return
			}
		}
	}
}
