package realtime

import (
	"net/http"
	"time"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 25 * time.Second
	ticketTTL  = 30
)

var errInvalidTicket = platformerrors.Unauthorized("invalid_ticket", "invalid or expired realtime ticket")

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
			CheckOrigin:     service.CheckOrigin,
		},
	}
}

func (h *Handler) Ticket(c *gin.Context) {
	ticket, err := h.service.IssueTicket(httpx.UserID(c), httpx.SessionID(c))
	if err != nil {
		httpx.Fail(c, "realtime.ticket", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, TicketResponse{Ticket: ticket, ExpiresIn: ticketTTL})
}

// Connect upgrades to a WebSocket. The stream is server -> client only;
// clients send messages through the REST API, which remains the source of truth.
func (h *Handler) Connect(c *gin.Context) {
	userID, sessionID, ok := h.service.Redeem(c.Query("ticket"))
	if !ok {
		httpx.Fail(c, "realtime.connect", errInvalidTicket)
		return
	}
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return // the upgrader already wrote the HTTP error
	}
	client := h.service.Register(userID, sessionID)

	// Reader: only used to process pongs and detect disconnects.
	go func() {
		defer h.service.Unregister(client)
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

	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		h.service.Unregister(client)
		_ = conn.Close()
	}()
	_ = conn.WriteJSON(map[string]string{"type": "ready"})
	for {
		select {
		case event, open := <-client.Send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !open {
				_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			if err := conn.WriteJSON(event); err != nil {
				return
			}
		case <-ticker.C:
			if !h.service.StillActive(c.Request.Context(), client) {
				_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "session revoked"))
				return
			}
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
