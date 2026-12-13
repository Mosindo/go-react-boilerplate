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
	interests, err := h.service.Interests(c.Request.Context())
	if err != nil {
		httpx.Fail(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": interests})
}

func (h *Handler) GetOwn(c *gin.Context) {
	h.respond(c, "profiles.get_own")(h.service.GetOwn(c.Request.Context(), httpx.UserID(c)))
}

func (h *Handler) Upsert(c *gin.Context) {
	var req UpsertProfileRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	h.respond(c, "profiles.upsert")(h.service.Upsert(c.Request.Context(), httpx.UserID(c), req))
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req PreferencesRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	h.respond(c, "profiles.preferences")(h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req))
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req LocationRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	h.respond(c, "profiles.location")(h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), *req.Latitude, *req.Longitude, req.City))
}

func (h *Handler) ClearLocation(c *gin.Context) {
	h.respond(c, "profiles.clear_location")(h.service.ClearLocation(c.Request.Context(), httpx.UserID(c)))
}

func (h *Handler) ReplaceInterests(c *gin.Context) {
	var req InterestsRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	h.respond(c, "profiles.interests_update")(h.service.ReplaceInterests(c.Request.Context(), httpx.UserID(c), req.Interests))
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	var req SettingsRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	h.respond(c, "profiles.settings")(h.service.UpdateSettings(c.Request.Context(), httpx.UserID(c), *req.IsVisible, *req.ShowDistance))
}

func (h *Handler) GetPublic(c *gin.Context) {
	targetID, err := httpx.UUIDParam(c, "userId")
	if err != nil {
		httpx.Fail(c, "profiles.get_public", err)
		return
	}
	profile, err := h.service.GetPublic(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		httpx.Fail(c, "profiles.get_public", err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) respond(c *gin.Context, op string) func(OwnProfile, error) {
	return func(profile OwnProfile, err error) {
		if err != nil {
			httpx.Fail(c, op, err)
			return
		}
		c.Header("Cache-Control", "private, no-store")
		c.JSON(http.StatusOK, profile)
	}
}
