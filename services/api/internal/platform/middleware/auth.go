package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AccessTokenType is the "typ" claim carried by access tokens.
const AccessTokenType = "access"

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrSessionInactive  = errors.New("session inactive")
	ErrAccountSuspended = errors.New("account suspended")
)

// Identity is the authenticated principal extracted from an access token.
type Identity struct {
	UserID    string
	SessionID string
}

// SessionValidator confirms that the session behind a token is still active
// (not revoked by logout/password reset, user not deleted or suspended).
type SessionValidator interface {
	ValidateSession(ctx context.Context, userID, sessionID string) error
}

// ParseAccessToken strictly validates an HS256 access token.
func ParseAccessToken(secret []byte, tokenString string) (Identity, error) {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok || token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil || !token.Valid {
		return Identity{}, ErrInvalidToken
	}

	if typ, _ := claims["typ"].(string); typ != AccessTokenType {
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
	return Identity{UserID: userID, SessionID: sessionID}, nil
}

// Authenticate parses the token and checks the session is still active.
func Authenticate(ctx context.Context, secret []byte, sessions SessionValidator, tokenString string) (Identity, error) {
	identity, err := ParseAccessToken(secret, tokenString)
	if err != nil {
		return Identity{}, err
	}
	if err := sessions.ValidateSession(ctx, identity.UserID, identity.SessionID); err != nil {
		return Identity{}, err
	}
	return identity, nil
}

func RequireUser(secret []byte, sessions SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentification requise.", "code": "unauthenticated"})
			return
		}

		identity, err := Authenticate(c.Request.Context(), secret, sessions, tokenString)
		switch {
		case err == nil:
		case errors.Is(err, ErrAccountSuspended):
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Ce compte est suspendu.", "code": "account_suspended"})
			return
		case errors.Is(err, ErrInvalidToken), errors.Is(err, ErrSessionInactive):
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session invalide ou expirée.", "code": "invalid_token"})
			return
		default:
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "Service momentanément indisponible.", "code": "unavailable"})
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
