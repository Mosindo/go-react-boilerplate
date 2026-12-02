package realtime

import (
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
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
			// Authentication relies on a single-use ticket obtained with a bearer token, not
			// on cookies, so cross-site WebSocket hijacking is not possible; any origin
			// (including native apps that send none) may connect.
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

func (h *Handler) Ticket(c *gin.Context) {
	out, err := h.service.IssueTicket(httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "realtime.ticket", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, out)
}

// Connect upgrades to WebSocket. The server only pushes events; client frames are read to
// detect disconnects and answer keep-alives, and are otherwise ignored.
func (h *Handler) Connect(c *gin.Context) {
	userID, err := h.service.Redeem(c.Query("ticket"))
	if err != nil {
		httpx.Fail(c, "realtime.connect", err)
		return
	}
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return // the upgrader already wrote an HTTP error
	}
	client := h.service.Register(userID)

	go func() {
		defer h.service.Unregister(client)
		conn.SetReadLimit(maxReadBytes)
		_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
		conn.SetPongHandler(func(string) error {
			return conn.SetReadDeadline(time.Now().Add(pongTimeout))
		})
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
			_ = conn.SetReadDeadline(time.Now().Add(pongTimeout))
		}
	}()

	go func() {
		ticker := time.NewTicker(pingInterval)
		defer func() {
			ticker.Stop()
			_ = conn.Close()
		}()
		_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"ready"}`)); err != nil {
			return
		}
		for {
			select {
			case msg, ok := <-client.Send():
				_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
				if !ok {
					_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
					return
				}
				if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
					return
				}
			case <-ticker.C:
				_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}
	}()
}
