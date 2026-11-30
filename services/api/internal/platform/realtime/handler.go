package realtime

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

const (
	pingInterval = 25 * time.Second
	writeTimeout = 10 * time.Second
)

// SessionChecker verifies that the session behind a ticket is still active.
type SessionChecker func(ctx context.Context, userID, sessionID string) bool

type Handler struct {
	hub          *Hub
	tickets      *Tickets
	sessionValid SessionChecker
}

func NewHandler(hub *Hub, tickets *Tickets, sessionValid SessionChecker) *Handler {
	return &Handler{hub: hub, tickets: tickets, sessionValid: sessionValid}
}

func (h *Handler) RegisterRoutes(r gin.IRouter, requireUser gin.HandlerFunc) {
	r.POST("/realtime/ticket", requireUser, h.IssueTicket)
	r.GET("/realtime", h.Connect)
}

// IssueTicket returns a 30s single-use ticket for the authenticated user.
func (h *Handler) IssueTicket(c *gin.Context) {
	id, err := h.tickets.Issue(c.GetString("userID"), c.GetString("sessionID"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal error", "code": "internal"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"ticket": id})
}

// Connect upgrades to a WebSocket. The stream is server -> client only;
// clients use REST for writes.
func (h *Handler) Connect(c *gin.Context) {
	userID, sessionID, ok := h.tickets.Consume(c.Query("ticket"))
	if !ok || !h.sessionValid(c.Request.Context(), userID, sessionID) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid ticket", "code": "invalid_ticket"})
		return
	}

	// Authentication relies on the single-use ticket, not on ambient
	// credentials such as cookies, so cross-origin WebSocket hijacking is not
	// possible and the Origin check can be skipped (native apps send none).
	conn, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	conn.SetReadLimit(1024)

	cl := h.hub.register(userID)
	defer h.hub.unregister(userID, cl)

	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	// Reader: drains control frames and detects client disconnects.
	go func() {
		defer cancel()
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			conn.Close(websocket.StatusNormalClosure, "")
			return
		case payload, open := <-cl.send:
			if !open {
				conn.Close(websocket.StatusPolicyViolation, "session ended")
				return
			}
			wctx, wcancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Write(wctx, websocket.MessageText, payload)
			wcancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			pctx, pcancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pctx)
			pcancel()
			if err != nil {
				return
			}
		}
	}
}
