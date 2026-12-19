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

var errorMap = []httpx.Mapped{
	{Err: ErrInvalidFirstName, Status: http.StatusBadRequest, Code: "invalid_first_name", Message: ErrInvalidFirstName.Error()},
	{Err: ErrInvalidBirthdate, Status: http.StatusBadRequest, Code: "invalid_birthdate", Message: ErrInvalidBirthdate.Error()},
	{Err: ErrUnderage, Status: http.StatusBadRequest, Code: "underage", Message: ErrUnderage.Error()},
	{Err: ErrInvalidGender, Status: http.StatusBadRequest, Code: "invalid_gender", Message: ErrInvalidGender.Error()},
	{Err: ErrTextTooLong, Status: http.StatusBadRequest, Code: "text_too_long", Message: ErrTextTooLong.Error()},
	{Err: ErrTooManyInterests, Status: http.StatusBadRequest, Code: "too_many_interests", Message: ErrTooManyInterests.Error()},
	{Err: ErrUnknownInterest, Status: http.StatusBadRequest, Code: "unknown_interest", Message: ErrUnknownInterest.Error()},
	{Err: ErrInvalidLocation, Status: http.StatusBadRequest, Code: "invalid_location", Message: ErrInvalidLocation.Error()},
	{Err: ErrInvalidPreferences, Status: http.StatusBadRequest, Code: "invalid_preferences", Message: ErrInvalidPreferences.Error()},
	{Err: ErrProfileHidden, Status: http.StatusNotFound, Code: "profile_not_found", Message: ErrProfileHidden.Error()},
}

func (h *Handler) respond(c *gin.Context, op string, p OwnProfile, err error) {
	if err != nil {
		httpx.Fail(c, op, err, errorMap...)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, p)
}

func (h *Handler) Me(c *gin.Context) {
	p, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "profiles.me", p, err)
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateProfileRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.service.Update(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.update", p, err)
}

func (h *Handler) SetLocation(c *gin.Context) {
	var req UpdateLocationRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.service.SetLocation(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.set_location", p, err)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	p, err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c))
	h.respond(c, "profiles.clear_location", p, err)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req UpdatePreferencesRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.update_preferences", p, err)
}

func (h *Handler) UpdateSettings(c *gin.Context) {
	var req UpdateSettingsRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	p, err := h.service.UpdateSettings(c.Request.Context(), httpx.UserID(c), req)
	h.respond(c, "profiles.update_settings", p, err)
}

func (h *Handler) Interests(c *gin.Context) {
	items, err := h.service.Interests(c.Request.Context())
	if err != nil {
		httpx.Fail(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": items})
}

func (h *Handler) Public(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	card, err := h.service.Public(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		httpx.Fail(c, "profiles.public", err, errorMap...)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, card)
}
