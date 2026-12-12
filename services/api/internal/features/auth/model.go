package auth

import (
	"time"

	"example.com/api/internal/platform/middleware"
)

type User struct {
	ID               string
	Email            string
	ProfileCompleted bool
	CreatedAt        time.Time
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,max=320"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,max=254"`
	Password string `json:"password" binding:"required,max=128"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required,max=512"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required,max=512"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,max=254"`
}

type ResetPasswordRequest struct {
	Email    string `json:"email" binding:"required,max=254"`
	Code     string `json:"code" binding:"required,max=32"`
	Password string `json:"password" binding:"required,min=8,max=128"`
}

type DeleteAccountRequest struct {
	Password string `json:"password" binding:"required,max=128"`
}

type MeResponse struct {
	ID               string    `json:"id"`
	Email            string    `json:"email"`
	CreatedAt        time.Time `json:"createdAt"`
	ProfileCompleted bool      `json:"profileCompleted"`
}

type AuthResponse struct {
	AccessToken  string     `json:"accessToken"`
	RefreshToken string     `json:"refreshToken"`
	User         MeResponse `json:"user"`
}

type ForgotPasswordResponse struct {
	Status       string `json:"status"`
	DevResetCode string `json:"devResetCode,omitempty"`
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
}

type accessTokenClaims = middleware.AccessClaims

func toMeResponse(user User) MeResponse {
	return MeResponse{
		ID:               user.ID,
		Email:            user.Email,
		CreatedAt:        user.CreatedAt,
		ProfileCompleted: user.ProfileCompleted,
	}
}
