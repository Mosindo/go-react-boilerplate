package chat

import (
	"net/http"

	"example.com/api/internal/features/notifications"
	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	list, err := h.service.Conversations(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 30, 50), httpx.Offset(c, 5000))
	if err != nil {
		httpx.Fail(c, "chat.list", err)
		return
	}
	c.JSON(http.StatusOK, ConversationsResponse{Conversations: list})
}

func (h *Handler) Get(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	conv, err := h.service.Conversation(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		httpx.Fail(c, "chat.get", err)
		return
	}
	c.JSON(http.StatusOK, conv)
}

func (h *Handler) Messages(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	before, err := notifications.ParseCursor(c)
	if err != nil {
		httpx.Fail(c, "chat.messages.cursor", err)
		return
	}
	res, err := h.service.Messages(c.Request.Context(), httpx.UserID(c), matchID, before, httpx.Limit(c, 30, 100))
	if err != nil {
		httpx.Fail(c, "chat.messages", err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Send(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "chat.send.bind", err)
		return
	}
	msg, err := h.service.Send(c.Request.Context(), httpx.UserID(c), matchID, req.Body)
	if err != nil {
		httpx.Fail(c, "chat.send", err)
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
		httpx.Fail(c, "chat.read", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Clear(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Clear(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		httpx.Fail(c, "chat.clear", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unmatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		httpx.Fail(c, "chat.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}
