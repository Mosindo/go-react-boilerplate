package discovery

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

func (h *Handler) Discover(c *gin.Context) {
	res, err := h.service.Discover(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 10, 20))
	if err != nil {
		httpx.Fail(c, "discovery.feed", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, res)
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "discovery.swipe.bind", err)
		return
	}
	res, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.TargetUserID), req.Action)
	if err != nil {
		httpx.Fail(c, "discovery.swipe", err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) LikesReceived(c *gin.Context) {
	res, err := h.service.LikesReceived(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 20, 50), httpx.Offset(c, 1000))
	if err != nil {
		httpx.Fail(c, "discovery.likes", err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) ResetPasses(c *gin.Context) {
	n, err := h.service.ResetPasses(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "discovery.reset_passes", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"reset": n})
}
