package safety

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

var cases = []httpx.Case{
	{Err: ErrUserNotFound, Status: http.StatusNotFound, Code: "not_found", Message: "user not found"},
	{Err: ErrSelf, Status: http.StatusBadRequest, Code: "invalid_target", Message: "you cannot target yourself"},
	{Err: ErrDetailsTooLong, Status: http.StatusBadRequest, Code: "details_too_long", Message: "details are too long"},
}

func (h *Handler) Block(c *gin.Context) {
	var req BlockRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.service.Block(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.UserID)); err != nil {
		httpx.FailWith(c, "safety.block", err, cases...)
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
		httpx.FailWith(c, "safety.unblock", err, cases...)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListBlocks(c *gin.Context) {
	blocks, err := h.service.ListBlocks(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.FailInternal(c, "safety.list_blocks", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, BlocksResponse{Blocks: blocks})
}

func (h *Handler) Report(c *gin.Context) {
	var req ReportRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	req.UserID = strings.ToLower(req.UserID)
	if err := h.service.Report(c.Request.Context(), httpx.UserID(c), req); err != nil {
		httpx.FailWith(c, "safety.report", err, cases...)
		return
	}
	c.Status(http.StatusNoContent)
}
