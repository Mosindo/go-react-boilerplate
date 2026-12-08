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

func (h *Handler) Candidates(c *gin.Context) {
	cards, err := h.service.Candidates(c.Request.Context(), httpx.UserID(c), httpx.QueryLimit(c, 10, 30))
	if err != nil {
		httpx.Fail(c, "discovery.candidates", err)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, CandidatesResponse{Candidates: cards})
}

func (h *Handler) Swipe(c *gin.Context) {
	var req SwipeRequest
	if !httpx.BindJSON(c, "discovery.swipe", &req) {
		return
	}
	resp, err := h.service.Swipe(c.Request.Context(), httpx.UserID(c), strings.ToLower(req.TargetUserID), req.Action)
	if err != nil {
		httpx.Fail(c, "discovery.swipe", err)
		return
	}
	status := http.StatusOK
	if resp.Matched {
		status = http.StatusCreated
	}
	c.JSON(status, resp)
}

func (h *Handler) ResetPasses(c *gin.Context) {
	n, err := h.service.ResetPasses(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, "discovery.reset_passes", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"restored": n})
}
