package discovery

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

func (h *Handler) Feed(c *gin.Context) {
	list, err := h.service.Feed(c.Request.Context(), httpx.UserID(c), httpx.Limit(c, 10, 30))
	if err != nil {
		httpx.Fail(c, "discovery.feed", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, FeedResponse{Profiles: list})
}
