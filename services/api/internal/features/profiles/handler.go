package profiles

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

func (h *Handler) GetMine(c *gin.Context) {
	profile, err := h.service.Get(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.get", err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdateMine(c *gin.Context) {
	var req UpdateProfileInput
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid profile payload", err)
		return
	}
	profile, err := h.service.Update(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.update", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req UpdatePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "invalid preferences payload", err)
		return
	}
	profile, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	if err != nil {
		h.fail(c, "profiles.preferences", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.BadRequest(c, "latitude and longitude are required", err)
		return
	}
	profile, err := h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), *req.Latitude, *req.Longitude)
	if err != nil {
		h.fail(c, "profiles.location", err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) ListInterests(c *gin.Context) {
	interests, err := h.service.ListInterests(c.Request.Context())
	if err != nil {
		httpx.Internal(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, InterestsResponse{Interests: interests})
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	if v, ok := IsValidation(err); ok {
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": v.Message, "code": "validation_failed", "field": v.Field})
		return
	}
	if errors.Is(err, ErrProfileNotFound) {
		httpx.Fail(c, http.StatusNotFound, "not_found", "profile not found", err)
		return
	}
	httpx.Internal(c, op, err)
}
