package realtime

import (
	"context"
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/middleware"
	platformrealtime "example.com/api/internal/platform/realtime"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 25 * time.Second
)

type Handler struct {
	service  *Service
	hub      *platformrealtime.Hub
	sessions middleware.SessionValidator
	upgrader websocket.Upgrader
}

func NewHandler(service *Service, hub *platformrealtime.Hub, sessions middleware.SessionValidator, allowedOrigins []string) *Handler {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[o] = true
	}
	return &Handler{
		service:  service,
		hub:      hub,
		sessions: sessions,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				// Native apps send no Origin; browsers must be allow-listed
				// (or any origin in development when ALLOWED_ORIGINS is empty).
				return origin == "" || len(allowed) == 0 || allowed[origin]
			},
		},
	}
}

func (h *Handler) Ticket(c *gin.Context) {
	ticket, err := h.service.IssueTicket(httpx.UserID(c), httpx.SessionID(c))
	if err != nil {
		httpx.Internal(c, "realtime.ticket", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, TicketResponse{Ticket: ticket, ExpiresIn: int(ticketTTL.Seconds())})
}

func (h *Handler) Connect(c *gin.Context) {
	userID, sessionID, err := h.service.VerifyTicket(c.Query("ticket"))
	if err != nil {
		httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "invalid ticket", nil)
		return
	}
	active, err := h.sessions.SessionActive(c.Request.Context(), sessionID, userID)
	if err != nil || !active {
		httpx.Fail(c, http.StatusUnauthorized, "unauthorized", "session expired", nil)
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return // the upgrader already answered
	}
	client, unsubscribe := h.hub.Subscribe(userID)
	defer unsubscribe()
	defer conn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Reader: only control frames are expected; any read error ends the session.
	go func() {
		defer cancel()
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
	}()

	_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"ready"}`)); err != nil {
		return
	}

	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-client.Done():
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseGoingAway, "resync"), time.Now().Add(writeWait))
			return
		case frame := <-client.Send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.TextMessage, frame); err != nil {
				return
			}
		case <-ticker.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)); err != nil {
				return
			}
		}
	}
}
