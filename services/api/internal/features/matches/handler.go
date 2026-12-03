package matches

import (
	"net/http"
	"strings"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

var cases = []httpx.Case{
	{Err: ErrNotFound, Status: http.StatusNotFound, Code: "not_found", Message: "conversation not found"},
	{Err: ErrEmptyMessage, Status: http.StatusBadRequest, Code: "empty_message", Message: "message is empty"},
	{Err: ErrTooLong, Status: http.StatusBadRequest, Code: "message_too_long", Message: "message is too long"},
}

func (h *Handler) List(c *gin.Context) {
	limit, ok := httpx.ParseLimit(c, DefaultMatches, MaxMatches)
	if !ok {
		return
	}
	var before *time.Time
	if raw := strings.TrimSpace(c.Query("before")); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.Fail(c, http.StatusBadRequest, "invalid_cursor", "invalid before cursor")
			return
		}
		before = &t
	}
	res, err := h.service.List(c.Request.Context(), httpx.UserID(c), before, limit)
	if err != nil {
		httpx.FailWith(c, "matches.list", err, cases...)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Get(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	m, err := h.service.Get(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		httpx.FailWith(c, "matches.get", err, cases...)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, m)
}

func (h *Handler) Messages(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	limit, ok := httpx.ParseLimit(c, DefaultMessages, MaxMessages)
	if !ok {
		return
	}
	before, ok := httpx.OptionalUUIDQuery(c, "before")
	if !ok {
		return
	}
	var cursor *string
	if before != "" {
		cursor = &before
	}
	res, err := h.service.Messages(c.Request.Context(), httpx.UserID(c), matchID, cursor, limit)
	if err != nil {
		httpx.FailWith(c, "matches.messages", err, cases...)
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
	var req SendRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	msg, err := h.service.Send(c.Request.Context(), httpx.UserID(c), matchID, req.Body)
	if err != nil {
		httpx.FailWith(c, "matches.send", err, cases...)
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
		httpx.FailWith(c, "matches.read", err, cases...)
		return
	}
	c.JSON(http.StatusOK, ReadResponse{ReadAt: readAt})
}

func (h *Handler) Unmatch(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Unmatch(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		httpx.FailWith(c, "matches.unmatch", err, cases...)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) UnreadTotal(c *gin.Context) {
	count, err := h.service.UnreadTotal(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.FailInternal(c, "matches.unread", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, UnreadResponse{Count: count})
}
