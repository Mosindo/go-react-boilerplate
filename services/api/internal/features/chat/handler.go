package chat

import (
	"net/http"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Conversations(c *gin.Context) {
	limit, ok := httpx.QueryInt(c, "limit", 30, 1, 50)
	if !ok {
		return
	}
	offset, ok := httpx.QueryInt(c, "offset", 0, 0, 10_000)
	if !ok {
		return
	}
	resp, err := h.service.ListConversations(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		httpx.Fail(c, "chat.conversations", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Messages(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	limit, ok := httpx.QueryInt(c, "limit", 30, 1, 100)
	if !ok {
		return
	}
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), matchID, c.Query("before"), limit)
	if err != nil {
		httpx.Fail(c, "chat.messages", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Send(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if !httpx.BindJSON(c, &req) {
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
