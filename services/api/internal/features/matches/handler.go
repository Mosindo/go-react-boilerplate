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

var errorMap = []httpx.Mapped{
	{Err: ErrMatchNotFound, Status: http.StatusNotFound, Code: "match_not_found", Message: ErrMatchNotFound.Error()},
	{Err: ErrEmptyMessage, Status: http.StatusBadRequest, Code: "empty_message", Message: ErrEmptyMessage.Error()},
	{Err: ErrMessageTooLong, Status: http.StatusBadRequest, Code: "message_too_long", Message: ErrMessageTooLong.Error()},
}

func (h *Handler) List(c *gin.Context) {
	limit, ok := httpx.QueryInt(c, "limit", 30, 1, 50)
	if !ok {
		return
	}
	offset, ok := httpx.QueryInt(c, "offset", 0, 0, 10_000)
	if !ok {
		return
	}
	items, hasMore, err := h.service.List(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		httpx.Fail(c, "matches.list", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, MatchesResponse{Matches: items, HasMore: hasMore})
}

func (h *Handler) Get(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	detail, err := h.service.Get(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		httpx.Fail(c, "matches.get", err, errorMap...)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, detail)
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
	var before *time.Time
	if raw := strings.TrimSpace(c.Query("before")); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			httpx.BadRequest(c, "invalid_query", "before must be an RFC 3339 timestamp")
			return
		}
		before = &t
	}
	res, err := h.service.Messages(c.Request.Context(), httpx.UserID(c), matchID, before, limit)
	if err != nil {
		httpx.Fail(c, "matches.messages", err, errorMap...)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, res)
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
		httpx.Fail(c, "matches.send", err, errorMap...)
		return
	}
	c.JSON(http.StatusCreated, msg)
}

func (h *Handler) MarkRead(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	receipt, err := h.service.MarkRead(c.Request.Context(), httpx.UserID(c), matchID)
	if err != nil {
		httpx.Fail(c, "matches.read", err, errorMap...)
		return
	}
	c.JSON(http.StatusOK, receipt)
}

func (h *Handler) Clear(c *gin.Context) {
	matchID, ok := httpx.UUIDParam(c, "matchId")
	if !ok {
		return
	}
	if err := h.service.Clear(c.Request.Context(), httpx.UserID(c), matchID); err != nil {
		httpx.Fail(c, "matches.clear", err, errorMap...)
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
		httpx.Fail(c, "matches.unmatch", err, errorMap...)
		return
	}
	c.Status(http.StatusNoContent)
}
