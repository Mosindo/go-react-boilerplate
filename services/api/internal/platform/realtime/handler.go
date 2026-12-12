package realtime

import (
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/middleware"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 25 * time.Second
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	// Connections are authenticated with a single-use ticket obtained through
	// a bearer-authenticated request, so the Origin header carries no
	// authority here (no ambient credentials are involved).
	CheckOrigin: func(*http.Request) bool { return true },
}

// Handler exposes the ticket endpoint and the WebSocket endpoint.
type Handler struct {
	broker   *Broker
	tickets  *Tickets
	sessions middleware.SessionChecker
}

func NewHandler(broker *Broker, tickets *Tickets, sessions middleware.SessionChecker) *Handler {
	return &Handler{broker: broker, tickets: tickets, sessions: sessions}
}

// RegisterRoutes wires the realtime endpoints.
func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	r.POST("/realtime/ticket", requireUser, h.IssueTicket)
	r.GET("/realtime", h.Connect)
}

func (h *Handler) IssueTicket(c *gin.Context) {
	ticket, expiresAt, err := h.tickets.Issue(httpx.UserID(c), c.GetString("sessionID"))
	if err != nil {
		httpx.Internal(c, "realtime.ticket", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, gin.H{"ticket": ticket, "expiresAt": expiresAt.UTC()})
}

func (h *Handler) Connect(c *gin.Context) {
	userID, sessionID, err := h.tickets.Consume(c.Query("ticket"))
	if err != nil {
		httpx.Error(c, http.StatusUnauthorized, "unauthorized", "invalid or expired ticket")
		return
	}
	if h.sessions != nil {
		active, err := h.sessions.SessionActive(c.Request.Context(), sessionID, userID)
		if err != nil || !active {
			httpx.Error(c, http.StatusUnauthorized, "unauthorized", "session expired")
			return
		}
	}
	c.Set("userID", userID)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return // the upgrader already wrote an HTTP error
	}
	cl := &client{userID: userID, send: make(chan []byte, 64), done: make(chan struct{})}
	h.broker.hub.add(cl)

	go readPump(conn, cl)
	writePump(conn, cl)
	h.broker.hub.remove(cl)
}

// readPump discards client frames; it exists to process pongs and detect closes.
func readPump(conn *websocket.Conn, cl *client) {
	defer cl.close()
	conn.SetReadLimit(512)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func writePump(conn *websocket.Conn, cl *client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = conn.Close()
	}()
	for {
		select {
		case frame := <-cl.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.TextMessage, frame); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-cl.done:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
			return
		}
	}
}
