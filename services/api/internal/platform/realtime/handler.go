package realtime

import (
	"context"
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	hub     *Hub
	tickets *TicketStore
}

func NewHandler(hub *Hub, tickets *TicketStore) *Handler {
	return &Handler{hub: hub, tickets: tickets}
}

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser, limit gin.HandlerFunc) {
	r.POST("/realtime/ticket", requireUser, limit, h.Ticket)
	r.GET("/realtime/ws", limit, h.Connect)
}

type TicketResponse struct {
	Ticket    string `json:"ticket"`
	ExpiresIn int    `json:"expiresIn"`
}

func (h *Handler) Ticket(c *gin.Context) {
	value, err := h.tickets.Issue(httpx.UserID(c))
	if err != nil {
		httpx.Internal(c, "realtime.ticket", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, TicketResponse{Ticket: value, ExpiresIn: int(ticketTTL.Seconds())})
}

func (h *Handler) Connect(c *gin.Context) {
	userID, ok := h.tickets.Redeem(c.Query("ticket"))
	if !ok {
		httpx.Fail(c, http.StatusUnauthorized, "invalid_ticket", "invalid or expired ticket", nil)
		return
	}

	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{
		// Authentication relies on the single-use ticket, not on ambient
		// cookies, so cross-site WebSocket hijacking is not possible and
		// native clients (which send no Origin) must be accepted.
		InsecureSkipVerify: true,
	})
	if err != nil {
		return
	}
	conn.SetReadLimit(1024)

	cl := h.hub.register(userID)
	defer h.hub.unregister(cl)

	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	// Reader: we do not accept client commands; reading keeps control frames
	// (ping/pong/close) flowing and detects disconnects.
	go func() {
		defer cancel()
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = conn.Close(websocket.StatusNormalClosure, "")
			return
		case <-cl.closed:
			_ = conn.Close(websocket.StatusPolicyViolation, "connection closed by server")
			return
		case msg := <-cl.send:
			writeCtx, writeCancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Write(writeCtx, websocket.MessageText, msg)
			writeCancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			pingCtx, pingCancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pingCtx)
			pingCancel()
			if err != nil {
				return
			}
		}
	}
}
