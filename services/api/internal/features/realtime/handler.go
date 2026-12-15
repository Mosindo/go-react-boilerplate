// Package realtime exposes the WebSocket endpoint that streams server events
// (messages, read receipts, matches, notifications) to signed-in clients.
package realtime

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/logger"
	platformrt "example.com/api/internal/platform/realtime"
	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

const (
	writeTimeout = 10 * time.Second
	pingInterval = 25 * time.Second
)

// SessionValidator re-checks that the socket's session is still active.
type SessionValidator interface {
	ValidateSession(ctx context.Context, userID, sessionID string) (bool, error)
}

type Handler struct {
	hub            *platformrt.Hub
	tickets        *platformrt.Tickets
	sessions       SessionValidator
	allowedOrigins []string
}

// NewHandler: allowedOrigins restricts browser origins when configured.
// Native clients send no Origin header; authentication relies on the
// single-use ticket, which a cross-site page cannot obtain.
func NewHandler(hub *platformrt.Hub, tickets *platformrt.Tickets, sessions SessionValidator, allowedOrigins []string) *Handler {
	return &Handler{hub: hub, tickets: tickets, sessions: sessions, allowedOrigins: originHosts(allowedOrigins)}
}

// originHosts converts "https://app.example.com" origins into the host
// patterns expected by websocket.AcceptOptions.OriginPatterns.
func originHosts(origins []string) []string {
	out := make([]string, 0, len(origins))
	for _, origin := range origins {
		if u, err := url.Parse(origin); err == nil && u.Host != "" {
			out = append(out, u.Host)
		} else if origin != "" {
			out = append(out, origin)
		}
	}
	return out
}

// Ticket issues a short-lived, single-use ticket for opening the socket.
func (h *Handler) Ticket(c *gin.Context) {
	ticket, err := h.tickets.Issue(httpx.UserID(c), httpx.SessionID(c))
	if err != nil {
		httpx.HandleError(c, "realtime.ticket", err, nil)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, gin.H{"ticket": ticket, "expiresIn": int(h.tickets.TTL().Seconds())})
}

// Connect upgrades the connection after redeeming the ticket.
func (h *Handler) Connect(c *gin.Context) {
	userID, sessionID, ok := h.tickets.Redeem(c.Query("ticket"))
	if !ok {
		httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "invalid or expired ticket")
		return
	}
	opts := &websocket.AcceptOptions{}
	if len(h.allowedOrigins) > 0 {
		opts.OriginPatterns = h.allowedOrigins
	} else {
		opts.InsecureSkipVerify = true
	}
	conn, err := websocket.Accept(c.Writer, c.Request, opts)
	if err != nil {
		logger.LogHandlerError(c, "realtime.accept", http.StatusBadRequest, err)
		return
	}
	conn.SetReadLimit(1024)
	c.Set("userID", userID)

	client := h.hub.Register(userID)
	defer h.hub.Unregister(client)

	// Clients never send data; CloseRead handles control frames and cancels
	// ctx when the peer goes away.
	ctx := conn.CloseRead(context.Background())
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			conn.Close(websocket.StatusNormalClosure, "")
			return
		case <-client.Done():
			conn.Close(websocket.StatusTryAgainLater, "reconnect")
			return
		case payload := <-client.Send:
			wctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Write(wctx, websocket.MessageText, payload)
			cancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			// A logged-out / revoked session must stop receiving events.
			vctx, vcancel := context.WithTimeout(ctx, writeTimeout)
			active, err := h.sessions.ValidateSession(vctx, userID, sessionID)
			vcancel()
			if err == nil && !active {
				conn.Close(websocket.StatusPolicyViolation, "session ended")
				return
			}
			pctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err = conn.Ping(pctx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

func RegisterRoutes(r gin.IRouter, h *Handler, requireUser gin.HandlerFunc) {
	r.POST("/realtime/ticket", requireUser, h.Ticket)
	r.GET("/realtime", h.Connect)
}
