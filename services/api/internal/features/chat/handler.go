package chat

import (
	"errors"
	"net/http"
	"strings"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListMatches(c *gin.Context) {
	list, err := h.service.ListMatches(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, DefaultMatchesPage, MaxMatchesPage), httpx.Offset(c))
	if err != nil {
		httpx.Internal(c, "chat.list_matches", err)
		return
	}
	c.JSON(http.StatusOK, MatchesResponse{Matches: list})
}

func (h *Handler) GetMatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	summary, err := h.service.GetMatch(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		writeError(c, "chat.get_match", err)
		return
	}
	c.JSON(http.StatusOK, summary)
}

func (h *Handler) Unmatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		writeError(c, "chat.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListMessages(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	before := strings.ToLower(strings.TrimSpace(c.Query("before")))
	if before != "" && !httpx.IsUUID(before) {
		httpx.BadRequest(c, "invalid before cursor")
		return
	}
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), matchID, before, httpx.Limit(c, DefaultMessagePage, MaxMessagePage))
	if err != nil {
		writeError(c, "chat.list_messages", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) SendMessage(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, ErrInvalidMessage.Error())
		return
	}
	msg, err := h.service.SendMessage(c.Request.Context(), httpx.UserID(c), matchID, req.Body)
	if err != nil {
		writeError(c, "chat.send_message", err)
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) MarkRead(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		writeError(c, "chat.mark_read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Hide(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Hide(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		writeError(c, "chat.hide", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeError(c *gin.Context, op string, err error) {
	switch {
	case errors.Is(err, ErrMatchNotFound):
		httpx.NotFound(c, "conversation not found")
	case errors.Is(err, ErrMessageNotFound):
		httpx.BadRequest(c, "unknown message cursor")
	case errors.Is(err, ErrInvalidMessage):
		httpx.BadRequest(c, err.Error())
	default:
		httpx.Internal(c, op, err)
	}
}
