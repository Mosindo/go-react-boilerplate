package profiles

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

func (h *Handler) Interests(c *gin.Context) {
	list, err := h.service.Interests(c.Request.Context())
	if err != nil {
		httpx.Fail(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": list})
}

func (h *Handler) Own(c *gin.Context) {
	resp, err := h.service.Own(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "profiles.own", resp, err)
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, "profiles.update.bind", err)
		return
	}
	resp, err := h.service.UpdateProfile(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.update", resp, err)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req UpdatePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, "profiles.preferences.bind", err)
		return
	}
	resp, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.preferences", resp, err)
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.InvalidBody(c, "profiles.location.bind", err)
		return
	}
	resp, err := h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), *req.Latitude, *req.Longitude)
	h.respond(c, "profiles.location", resp, err)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	resp, err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "profiles.location.clear", resp, err)
}

func (h *Handler) Public(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	profile, err := h.service.Public(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		httpx.Fail(c, "profiles.public", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) respond(c *gin.Context, op string, resp OwnProfileResponse, err error) {
	if err != nil {
		httpx.Fail(c, op, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, resp)
}
