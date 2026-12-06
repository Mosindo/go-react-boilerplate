package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

// SessionChecker confirms that the session behind an access token is still active
// (not revoked by logout, password reset or account deletion).
type SessionChecker interface {
	IsSessionActive(ctx context.Context, sessionID, userID string) (bool, error)
}

// Identity is the authenticated principal extracted from a valid access token.
type Identity struct {
	UserID    string
	SessionID string
}

// TokenValidator validates HS256 access tokens with strict claim checks.
type TokenValidator struct {
	secret   []byte
	sessions SessionChecker
}

func NewTokenValidator(secret []byte, sessions SessionChecker) *TokenValidator {
	return &TokenValidator{secret: secret, sessions: sessions}
}

func (v *TokenValidator) Validate(ctx context.Context, tokenString string) (Identity, error) {
	if strings.TrimSpace(tokenString) == "" {
		return Identity{}, ErrInvalidToken
	}

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method type")
			}
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return v.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil || !token.Valid {
		return Identity{}, ErrInvalidToken
	}

	userID, ok := stringClaim(claims, "uid")
	if !ok {
		return Identity{}, ErrInvalidToken
	}
	sessionID, ok := stringClaim(claims, "sid")
	if !ok {
		return Identity{}, ErrInvalidToken
	}

	if v.sessions != nil {
		active, err := v.sessions.IsSessionActive(ctx, sessionID, userID)
		if err != nil {
			return Identity{}, err
		}
		if !active {
			return Identity{}, ErrInvalidToken
		}
	}

	return Identity{UserID: userID, SessionID: sessionID}, nil
}

// RequireUser rejects requests without a valid bearer access token.
func RequireUser(validator *TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentification requise.", "code": "missing_token"})
			return
		}

		identity, err := validator.Validate(c.Request.Context(), tokenString)
		if err != nil {
			if errors.Is(err, ErrInvalidToken) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session invalide ou expirée.", "code": "invalid_token"})
				return
			}
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "Service temporairement indisponible.", "code": "unavailable"})
			return
		}

		c.Set("userID", identity.UserID)
		c.Set("sessionID", identity.SessionID)
		c.Next()
	}
}

func bearerToken(header string) string {
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func stringClaim(claims jwt.MapClaims, key string) (string, bool) {
	value, ok := claims[key].(string)
	if !ok || strings.TrimSpace(value) == "" {
		return "", false
	}
	return value, true
}
