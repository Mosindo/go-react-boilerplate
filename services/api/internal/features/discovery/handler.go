package discovery

import (
	"errors"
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
	cards, err := h.service.Feed(c.Request.Context(), httpx.UserID(c), httpx.Limit(c.Query("limit"), 10, 20))
	if err != nil {
		if errors.Is(err, ErrProfileIncomplete) {
			httpx.Fail(c, http.StatusConflict, "profile_incomplete", err.Error(), nil)
			return
		}
		httpx.Internal(c, "discovery.feed", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, FeedResponse{Profiles: cards})
}
