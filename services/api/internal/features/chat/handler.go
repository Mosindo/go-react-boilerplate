package chat

import (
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

var chatErrors = httpx.ErrorMapping{
	ErrConversationNotFound: {Status: http.StatusNotFound, Code: "conversation_not_found", Message: "conversation not found"},
	ErrEmptyMessage:         {Status: http.StatusBadRequest, Code: "empty_message", Message: "message is empty"},
	ErrMessageTooLong:       {Status: http.StatusBadRequest, Code: "message_too_long", Message: "messages are limited to 2000 characters"},
	ErrInvalidCursor:        {Status: http.StatusBadRequest, Code: "invalid_cursor", Message: "invalid cursor"},
}

func (h *Handler) List(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	before := strings.ToLower(strings.TrimSpace(c.Query("before")))
	if before != "" && !httpx.IsUUID(before) {
		httpx.HandleError(c, "chat.list.cursor", ErrInvalidCursor, chatErrors)
		return
	}
	res, err := h.service.List(c.Request.Context(), httpx.UserID(c), matchID, before, httpx.Limit(c, 30, 100))
	if err != nil {
		httpx.HandleError(c, "chat.list", err, chatErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Send(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "chat.send.bind", err)
		return
	}
	msg, err := h.service.Send(c.Request.Context(), httpx.UserID(c), matchID, req.Body)
	if err != nil {
		httpx.HandleError(c, "chat.send", err, chatErrors)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": msg})
}

func (h *Handler) MarkRead(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		httpx.HandleError(c, "chat.read", err, chatErrors)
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
		httpx.HandleError(c, "chat.hide", err, chatErrors)
		return
	}
	c.Status(http.StatusNoContent)
}
