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

var validationCases = []httpx.Case{
	{Err: ErrInvalidFirstName, Status: http.StatusBadRequest, Code: "invalid_first_name", Message: "invalid first name"},
	{Err: ErrInvalidBirthdate, Status: http.StatusBadRequest, Code: "invalid_birthdate", Message: "invalid birthdate"},
	{Err: ErrTooYoung, Status: http.StatusBadRequest, Code: "too_young", Message: "you must be at least 18 years old"},
	{Err: ErrInvalidGender, Status: http.StatusBadRequest, Code: "invalid_gender", Message: "invalid gender"},
	{Err: ErrBioTooLong, Status: http.StatusBadRequest, Code: "bio_too_long", Message: "bio is too long"},
	{Err: ErrTooManyInterests, Status: http.StatusBadRequest, Code: "too_many_interests", Message: "too many interests"},
	{Err: ErrUnknownInterest, Status: http.StatusBadRequest, Code: "unknown_interest", Message: "unknown interest"},
	{Err: ErrInvalidPreferences, Status: http.StatusBadRequest, Code: "invalid_preferences", Message: "invalid preferences"},
	{Err: ErrInvalidLocation, Status: http.StatusBadRequest, Code: "invalid_location", Message: "invalid location"},
	{Err: ErrBirthdateLocked, Status: http.StatusConflict, Code: "birthdate_locked", Message: "birthdate cannot be changed"},
	{Err: ErrProfileRequired, Status: http.StatusConflict, Code: "profile_required", Message: "create your profile first"},
	{Err: ErrNotFound, Status: http.StatusNotFound, Code: "not_found", Message: "profile not found"},
}

func (h *Handler) respondMe(c *gin.Context, op string, me Me, err error) {
	if err != nil {
		httpx.FailWith(c, op, err, validationCases...)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, me)
}

func (h *Handler) GetMe(c *gin.Context) {
	me, err := h.service.Me(c.Request.Context(), httpx.UserID(c))
	if err == ErrNotFound {
		httpx.Fail(c, http.StatusUnauthorized, "invalid_token", "account not found")
		return
	}
	h.respondMe(c, "profiles.me", me, err)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var in ProfileInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	me, err := h.service.UpdateProfile(c.Request.Context(), httpx.UserID(c), in)
	h.respondMe(c, "profiles.update", me, err)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var in PreferencesInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	me, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), in)
	h.respondMe(c, "profiles.preferences", me, err)
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var in LocationInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	me, err := h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), in)
	h.respondMe(c, "profiles.location", me, err)
}

func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var in PrivacyInput
	if !httpx.BindJSON(c, &in) {
		return
	}
	me, err := h.service.UpdatePrivacy(c.Request.Context(), httpx.UserID(c), in)
	h.respondMe(c, "profiles.privacy", me, err)
}

func (h *Handler) Interests(c *gin.Context) {
	interests, err := h.service.Interests(c.Request.Context())
	if err != nil {
		httpx.FailInternal(c, "profiles.interests", err)
		return
	}
	c.Header("Cache-Control", "public, max-age=3600")
	c.JSON(http.StatusOK, InterestsResponse{Interests: interests})
}

func (h *Handler) View(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	profile, err := h.service.View(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		httpx.FailWith(c, "profiles.view", err, validationCases...)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, profile)
}
