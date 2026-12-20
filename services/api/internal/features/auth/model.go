package auth

import "time"

// User is an account as seen by the auth service.
type User struct {
	ID              string
	Email           string
	CreatedAt       time.Time
	HasProfile      bool
	PhotoCount      int
	ProfileComplete bool
}

type RegisterRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	AcceptTerms bool   `json:"acceptTerms"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"newPassword"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type DeleteAccountRequest struct {
	Password string `json:"password"`
}

type MeResponse struct {
	ID              string    `json:"id"`
	Email           string    `json:"email"`
	CreatedAt       time.Time `json:"createdAt"`
	HasProfile      bool      `json:"hasProfile"`
	PhotoCount      int       `json:"photoCount"`
	ProfileComplete bool      `json:"profileComplete"`
}

type AuthResponse struct {
	AccessToken  string     `json:"accessToken"`
	RefreshToken string     `json:"refreshToken"`
	User         MeResponse `json:"user"`
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
}

func toMeResponse(u User) MeResponse {
	return MeResponse{
		ID:              u.ID,
		Email:           u.Email,
		CreatedAt:       u.CreatedAt,
		HasProfile:      u.HasProfile,
		PhotoCount:      u.PhotoCount,
		ProfileComplete: u.ProfileComplete,
	}
}
