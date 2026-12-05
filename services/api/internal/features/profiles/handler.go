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
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, InterestsResponse{Interests: interests})
}

func (h *Handler) respondMine(c *gin.Context, op string) {
	resp, err := h.service.MyProfile(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		httpx.Fail(c, op, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *Handler) GetMine(c *gin.Context) {
	h.respondMine(c, "profiles.get_mine")
}

func (h *Handler) SaveProfile(c *gin.Context) {
	var in ProfileInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if err := h.service.SaveProfile(c.Request.Context(), httpx.UserID(c), in); err != nil {
		httpx.Fail(c, "profiles.save", err)
		return
	}
	h.respondMine(c, "profiles.save")
}

func (h *Handler) SavePreferences(c *gin.Context) {
	var in PreferencesInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if err := h.service.SavePreferences(c.Request.Context(), httpx.UserID(c), in); err != nil {
		httpx.Fail(c, "profiles.save_preferences", err)
		return
	}
	h.respondMine(c, "profiles.save_preferences")
}

func (h *Handler) SetLocation(c *gin.Context) {
	var in LocationInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), *in.Latitude, *in.Longitude); err != nil {
		httpx.Fail(c, "profiles.set_location", err)
		return
	}
	h.respondMine(c, "profiles.set_location")
}

func (h *Handler) ClearLocation(c *gin.Context) {
	if err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c)); err != nil {
		httpx.Fail(c, "profiles.clear_location", err)
		return
	}
	h.respondMine(c, "profiles.clear_location")
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	var in SettingsInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if err := h.service.UpdateSettings(c.Request.Context(), httpx.UserID(c), in); err != nil {
		httpx.Fail(c, "profiles.update_settings", err)
		return
	}
	h.respondMine(c, "profiles.update_settings")
}

func (h *Handler) View(c *gin.Context) {
	targetID, ok := httpx.PathUUID(c, "userId")
	if !ok {
		return
	}
	card, err := h.service.ViewProfile(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		httpx.Fail(c, "profiles.view", err)
		return
	}
	c.JSON(http.StatusOK, card)
}
