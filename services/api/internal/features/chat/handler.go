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

func (h *Handler) ListMatches(c *gin.Context) {
	resp, err := h.service.ListMatches(c.Request.Context(), httpx.UserID(c), c.Query("cursor"), httpx.QueryLimit(c, 20, 50))
	if err != nil {
		httpx.Fail(c, "chat.list_matches", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetMatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	resp, err := h.service.GetMatch(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		httpx.Fail(c, "chat.get_match", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) ListMessages(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	resp, err := h.service.ListMessages(c.Request.Context(), httpx.UserID(c), matchID, strings.ToLower(strings.TrimSpace(c.Query("before"))), httpx.QueryLimit(c, 30, 100))
	if err != nil {
		httpx.Fail(c, "chat.list_messages", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Send(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	var req SendMessageRequest
	if !httpx.BindJSON(c, "chat.send", &req) {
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
	readAt, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		httpx.Fail(c, "chat.mark_read", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"readAt": readAt})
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
