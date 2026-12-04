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

func (h *Handler) Interests(c *gin.Context) {
	interests, err := h.service.Interests(c.Request.Context())
	if err != nil {
		httpx.Internal(c, err)
		return
	}
	c.JSON(http.StatusOK, InterestsResponse{Interests: interests})
}

func (h *Handler) MyProfile(c *gin.Context) {
	resp, err := h.service.MyProfile(c.Request.Context(), httpx.UserID(c))
	respond(c, resp, err)
}

func (h *Handler) UpsertProfile(c *gin.Context) {
	var req UpsertProfileRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	resp, err := h.service.UpsertProfile(c.Request.Context(), httpx.UserID(c), req)
	respond(c, resp, err)
}

func (h *Handler) UpdatePreferences(c *gin.Context) {
	var req PreferencesRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	resp, err := h.service.UpdatePreferences(c.Request.Context(), httpx.UserID(c), req)
	respond(c, resp, err)
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	var req LocationRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	resp, err := h.service.UpdateLocation(c.Request.Context(), httpx.UserID(c), req)
	respond(c, resp, err)
}

func (h *Handler) UpdatePrivacy(c *gin.Context) {
	var req PrivacyRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	resp, err := h.service.UpdatePrivacy(c.Request.Context(), httpx.UserID(c), req)
	respond(c, resp, err)
}

func (h *Handler) PublicProfile(c *gin.Context) {
	targetID, ok := httpx.UUIDParam(c, "userId")
	if !ok {
		return
	}
	profile, err := h.service.PublicProfile(c.Request.Context(), httpx.UserID(c), targetID)
	switch {
	case err == nil:
		c.JSON(http.StatusOK, profile)
	case errors.Is(err, ErrNotFound):
		httpx.Fail(c, http.StatusNotFound, "profile_not_found", "Ce profil n'est pas disponible.", err)
	default:
		httpx.Internal(c, err)
	}
}

func respond(c *gin.Context, resp MyProfileResponse, err error) {
	var verr *ValidationError
	switch {
	case err == nil:
		c.JSON(http.StatusOK, resp)
	case errors.As(err, &verr):
		httpx.BadRequest(c, verr.Code, verr.Message)
	case errors.Is(err, ErrProfileRequired):
		httpx.Fail(c, http.StatusConflict, "profile_required", "Créez d'abord votre profil.", err)
	default:
		httpx.Internal(c, err)
	}
}
