package profiles

import (
	"errors"
	"net/http"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
	media   media.Resolver
}

func NewHandler(service *Service, resolver media.Resolver) *Handler {
	return &Handler{service: service, media: resolver}
}

func (h *Handler) fail(c *gin.Context, op string, err error) {
	if httpx.HandleValidation(c, err) {
		return
	}
	if errors.Is(err, ErrNotFound) {
		httpx.Fail(c, http.StatusNotFound, httpx.CodeNotFound, "Create your profile first.")
		return
	}
	httpx.FailInternal(c, op, err)
}

func (h *Handler) Get(c *gin.Context) {
	p, err := h.service.Get(c.Request.Context(), httpx.UserID(c), h.media.For(c))
	if err != nil {
		h.fail(c, "profiles.get", err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) Upsert(c *gin.Context) {
	var in ProfileInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	p, err := h.service.Upsert(c.Request.Context(), httpx.UserID(c), in, h.media.For(c))
	if err != nil {
		h.fail(c, "profiles.upsert", err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) SetLocation(c *gin.Context) {
	var in LocationInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	if err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), in); err != nil {
		h.fail(c, "profiles.set_location", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	if err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c)); err != nil {
		h.fail(c, "profiles.clear_location", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) SetVisibility(c *gin.Context) {
	var in VisibilityInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	p, err := h.service.SetVisibility(c.Request.Context(), httpx.UserID(c), in, h.media.For(c))
	if err != nil {
		h.fail(c, "profiles.set_visibility", err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) GetPreferences(c *gin.Context) {
	p, err := h.service.GetPreferences(c.Request.Context(), httpx.UserID(c))
	if err != nil {
		h.fail(c, "profiles.get_preferences", err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var in Preferences
	if !httpx.BindJSON(c, &in) {
		return
	}
	p, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), in)
	if err != nil {
		h.fail(c, "profiles.update_preferences", err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *Handler) ListInterests(c *gin.Context) {
	interests, err := h.service.ListInterests(c.Request.Context())
	if err != nil {
		h.fail(c, "profiles.list_interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": interests})
}
