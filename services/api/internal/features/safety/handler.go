package safety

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

var errorMap = []httpx.Mapped{
	{Err: ErrSelfAction, Status: http.StatusBadRequest, Code: "self_action", Message: ErrSelfAction.Error()},
	{Err: ErrUserNotFound, Status: http.StatusNotFound, Code: "user_not_found", Message: ErrUserNotFound.Error()},
	{Err: ErrInvalidReason, Status: http.StatusBadRequest, Code: "invalid_reason", Message: ErrInvalidReason.Error()},
	{Err: ErrDetailsTooLong, Status: http.StatusBadRequest, Code: "text_too_long", Message: ErrDetailsTooLong.Error()},
}

func (h *Handler) Block(c *gin.Context) {
	var req BlockRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if !httpx.IsUUID(req.UserID) {
		httpx.BadRequest(c, "invalid_id", "invalid userId")
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), req.UserID); err != nil {
		httpx.Fail(c, "safety.block", err, errorMap...)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) Unblock(c *gin.Context) {
	userID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	if err := h.service.Unblock(c.Request.Context(), httpx.UserID(c), userID); err != nil {
		httpx.Fail(c, "safety.unblock", err, errorMap...)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) List(c *gin.Context) {
	limit, ok := httpx.QueryInt(c, "limit", 50, 1, 100)
	if !ok {
		return
	}
	offset, ok := httpx.QueryInt(c, "offset", 0, 0, 10_000)
	if !ok {
		return
	}
	items, err := h.service.List(c.Request.Context(), httpx.UserID(c), limit, offset)
	if err != nil {
		httpx.Fail(c, "safety.list_blocks", err)
		return
	}
	c.JSON(http.StatusOK, BlocksResponse{Blocks: items})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if !httpx.IsUUID(req.UserID) {
		httpx.BadRequest(c, "invalid_id", "invalid userId")
		return
	}
	if err := h.service.Report(c.Request.Context(), httpx.UserID(c), req.UserID, req.Reason, req.Details); err != nil {
		httpx.Fail(c, "safety.report", err, errorMap...)
		return
	}
	c.Status(http.StatusAccepted)
}
