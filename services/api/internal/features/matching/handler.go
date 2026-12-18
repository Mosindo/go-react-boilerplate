package matching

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

func (h *Handler) Discover(c *gin.Context) {
	limit := httpx.ParseLimit(c.Query("limit"), DefaultDiscoveryLimit, MaxDiscoveryLimit)
	cards, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), limit)
	if err != nil {
		h.fail(c, "matching.discover", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, DiscoveryResponse{Profiles: cards})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Fail(c, http.StatusBadRequest, "matching.swipe.bind", "invalid request", err)
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.TargetUserID))
	if !httpx.IsUUID(target) {
		httpx.Fail(c, http.StatusBadRequest, "matching.swipe.validate", "invalid targetUserId", nil)
		return
	}
	resp, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), target, req.Action)
	if err != nil {
		h.fail(c, "matching.swipe", err)
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) Unmatch(c *gin.Context) {
	otherID, ok := httpx.PathUUID(c, "userId", "matching.unmatch.validate")
	if !ok {
		return
	}
	if err := h.service.EndMatch(c.Request.Context(), httpx.UserID(c), otherID); err != nil {
		h.fail(c, "matching.unmatch", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) fail(c *gin.Context, operation string, err error) {
	switch {
	case errors.Is(err, ErrProfileIncomplete):
		httpx.Fail(c, http.StatusForbidden, operation, err.Error(), nil)
	case errors.Is(err, ErrSelfSwipe):
		httpx.Fail(c, http.StatusBadRequest, operation, err.Error(), nil)
	case errors.Is(err, ErrTargetUnavailable), errors.Is(err, ErrMatchNotFound):
		httpx.Fail(c, http.StatusNotFound, operation, err.Error(), nil)
	case errors.Is(err, ErrAlreadySwiped):
		httpx.Fail(c, http.StatusConflict, operation, err.Error(), nil)
	default:
		httpx.Fail(c, http.StatusInternalServerError, operation, "could not process request", err)
	}
}
