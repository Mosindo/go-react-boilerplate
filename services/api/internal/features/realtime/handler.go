package realtime

import (
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/logger"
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
	upgrader websocket.Upgrader
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Authentication relies on a single-use ticket, not on cookies, so a
			// cross-origin page cannot ride an ambient session: any origin is fine.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

func (h *Handler) Ticket(c *gin.Context) {
	resp, err := h.service.IssueTicket(httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "realtime.ticket", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, resp)
}

// Connect upgrades to a WebSocket. The stream is server -> client only: clients
// use the REST API for mutations and treat events as cache invalidation hints.
func (h *Handler) Connect(c *gin.Context) {
	userID, ok := h.service.Redeem(c.Query("ticket"))
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, httpx.ErrorBody{Error: "invalid ticket", Code: "unauthorized"})
		return
	}
	ws, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.LogHandlerError(c, "realtime.upgrade", http.StatusBadRequest, err)
		return
	}
	hub := h.service.Hub()
	conn := hub.Subscribe(userID)
	defer func() {
		hub.Unsubscribe(userID, conn)
		_ = ws.Close()
	}()

	// Reader: only handles control frames and detects disconnects.
	ws.SetReadLimit(512)
	_ = ws.SetReadDeadline(time.Now().Add(pongWait))
	ws.SetPongHandler(func(string) error {
		return ws.SetReadDeadline(time.Now().Add(pongWait))
	})
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		for {
			if _, _, err := ws.ReadMessage(); err != nil {
				return
			}
		}
	}()

	_ = ws.SetWriteDeadline(time.Now().Add(writeWait))
	if err := ws.WriteMessage(websocket.TextMessage, []byte(`{"type":"ready"}`)); err != nil {
		return
	}

	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()
	for {
		select {
		case msg := <-conn.Send:
			_ = ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := ws.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-conn.Done():
			_ = ws.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "closed"), time.Now().Add(writeWait))
			return
		case <-readerDone:
			return
		case <-c.Request.Context().Done():
			return
		}
	}
}
