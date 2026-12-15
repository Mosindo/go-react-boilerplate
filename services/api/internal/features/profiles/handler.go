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

var profileErrors = httpx.ErrorMapping{
	ErrProfileNotFound:    {Status: http.StatusNotFound, Code: "profile_not_found", Message: "profile not found"},
	ErrInvalidFirstName:   {Status: http.StatusBadRequest, Code: "invalid_first_name", Message: "first name must contain letters only (max 40)"},
	ErrInvalidBirthdate:   {Status: http.StatusBadRequest, Code: "invalid_birthdate", Message: "invalid birthdate"},
	ErrUnderage:           {Status: http.StatusBadRequest, Code: "underage", Message: "you must be at least 18 to use Meetsme"},
	ErrBirthdateLocked:    {Status: http.StatusBadRequest, Code: "birthdate_locked", Message: "birthdate cannot be changed"},
	ErrInvalidGender:      {Status: http.StatusBadRequest, Code: "invalid_gender", Message: "invalid gender"},
	ErrTextTooLong:        {Status: http.StatusBadRequest, Code: "text_too_long", Message: "one of the fields is too long"},
	ErrInvalidInterests:   {Status: http.StatusBadRequest, Code: "invalid_interests", Message: "invalid interests (max 10)"},
	ErrInvalidPreferences: {Status: http.StatusBadRequest, Code: "invalid_preferences", Message: "invalid preferences"},
	ErrInvalidLocation:    {Status: http.StatusBadRequest, Code: "invalid_location", Message: "invalid location"},
}

func (h *Handler) Interests(c *gin.Context) {
	items, err := h.service.ListInterests(c.Request.Context())
	if err != nil {
		httpx.HandleError(c, "profiles.interests", err, profileErrors)
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	c.JSON(http.StatusOK, gin.H{"interests": items})
}

func (h *Handler) respondOwn(c *gin.Context, op string, p OwnProfile, err error) {
	if err != nil {
		httpx.HandleError(c, op, err, profileErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, gin.H{"profile": p})
}

func (h *Handler) GetMine(c *gin.Context) {
	p, err := h.service.GetOwnProfile(c.Request.Context(), httpx.UserID(c))
	h.respondOwn(c, "profiles.get_mine", p, err)
}

func (h *Handler) UpsertMine(c *gin.Context) {
	var req UpsertProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "profiles.upsert.bind", err)
		return
	}
	p, err := h.service.UpsertProfile(c.Request.Context(), httpx.UserID(c), req)
	h.respondOwn(c, "profiles.upsert", p, err)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req UpdatePreferencesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "profiles.preferences.bind", err)
		return
	}
	p, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	h.respondOwn(c, "profiles.preferences", p, err)
}

func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var req UpdatePrivacyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "profiles.privacy.bind", err)
		return
	}
	p, err := h.service.UpdatePrivacy(c.Request.Context(), httpx.UserID(c), req)
	h.respondOwn(c, "profiles.privacy", p, err)
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.FailBadRequest(c, "profiles.location.bind", err)
		return
	}
	p, err := h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), req)
	h.respondOwn(c, "profiles.location", p, err)
}

func (h *Handler) ClearLocation(c *gin.Context) {
	p, err := h.service.ClearLocation(c.Request.Context(), httpx.UserID(c))
	h.respondOwn(c, "profiles.location.clear", p, err)
}

func (h *Handler) GetCard(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	card, err := h.service.GetCard(c.Request.Context(), httpx.UserID(c), targetID)
	if err != nil {
		httpx.HandleError(c, "profiles.card", err, profileErrors)
		return
	}
	httpx.NoStore(c)
	c.JSON(http.StatusOK, gin.H{"profile": card})
}
