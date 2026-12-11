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
	limit, ok := httpx.QueryInt(c, "limit", 10, 1, 30)
	if !ok {
		return
	}
	resp, err := h.service.Feed(c.Request.Context(), httpx.UserID(c), limit, c.Query("exclude"))
	if err != nil {
		httpx.Fail(c, "discovery.feed", err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
