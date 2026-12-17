package realtime

import (
	"net/http"
	"strings"

	"example.com/api/internal/platform/httpx"
	platformrealtime "example.com/api/internal/platform/realtime"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	hub *platformrealtime.Hub
}

func NewHandler(hub *platformrealtime.Hub) *Handler {
	return &Handler{hub: hub}
}

// Ticket issues a single-use token valid for 30 seconds.
func (h *Handler) Ticket(c *gin.Context) {
	ticket, expiresAt, err := h.hub.IssueTicket(httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "realtime.ticket", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusCreated, gin.H{"ticket": ticket, "expiresAt": expiresAt})
}

// Connect upgrades to a WebSocket after redeeming the ticket.
func (h *Handler) Connect(c *gin.Context) {
	userID, ok := h.hub.RedeemTicket(strings.TrimSpace(c.Query("ticket")))
	if !ok {
		httpx.Fail(c, "realtime.connect", httpx.ErrUnauthorized)
		return
	}
	c.Set("userID", userID)
	if err := h.hub.Serve(c.Writer, c.Request, userID); err != nil {
		// The upgrader already wrote an HTTP error response.
		c.Abort()
	}
}
