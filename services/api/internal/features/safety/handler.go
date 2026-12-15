package safety

import (
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

var safetyErrors = httpx.ErrorMapping{
	ErrSelfAction:    {Status: http.StatusBadRequest, Code: "self_action", Message: "you cannot do this to yourself"},
	ErrUserNotFound:  {Status: http.StatusNotFound, Code: "user_not_found", Message: "user not found"},
	ErrInvalidReason: {Status: http.StatusBadRequest, Code: "invalid_reason", Message: "invalid report reason"},
	ErrDetailsLength: {Status: http.StatusBadRequest, Code: "details_too_long", Message: "details are limited to 1000 characters"},
	ErrAlreadyReport: {Status: http.StatusConflict, Code: "already_reported", Message: "you already reported this person"},
	ErrNotBlocked:    {Status: http.StatusNotFound, Code: "not_blocked", Message: "this person is not blocked"},
}

func (h *Handler) Block(c *gin.Context) {
	var req BlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "safety.block.bind", err)
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), req.UserID); err != nil {
		httpx.HandleError(c, "safety.block", err, safetyErrors)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unblock(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	if err := h.service.Unblock(c.Request.Context(), httpx.UserID(c), targetID); err != nil {
		httpx.HandleError(c, "safety.unblock", err, safetyErrors)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListBlocked(c *gin.Context) {
	items, err := h.service.ListBlocked(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 50, 100), httpx.Offset(c))
	if err != nil {
		httpx.HandleError(c, "safety.blocks.list", err, safetyErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, gin.H{"blocks": items})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "safety.report.bind", err)
		return
	}
	if err := h.service.Report(c.Request.Context(), httpx.UserID(c), req); err != nil {
		httpx.HandleError(c, "safety.report", err, safetyErrors)
		return
	}
	logger.LogHandlerEvent(c, "safety.report.created", http.StatusCreated, map[string]string{"reported_user_id": req.UserID, "reason": req.Reason})
	c.Status(http.StatusCreated)
}
