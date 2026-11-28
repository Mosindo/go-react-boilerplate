package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AccessClaims are the identity claims carried by an access token.
type AccessClaims struct {
	UserID    string
	SessionID string
}

var ErrInvalidToken = errors.New("invalid token")

// ParseAccessToken strictly validates an HS256 access token: signing method,
// algorithm, mandatory expiration and required identity claims.
func ParseAccessToken(secret []byte, tokenString string) (AccessClaims, error) {
	if strings.TrimSpace(tokenString) == "" || len(tokenString) > 4096 {
		return AccessClaims{}, ErrInvalidToken
	}

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method type")
		}
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return AccessClaims{}, ErrInvalidToken
	}

	expiresAt, err := claims.GetExpirationTime()
	if err != nil || expiresAt == nil {
		return AccessClaims{}, ErrInvalidToken
	}

	userID, ok := stringClaim(claims, "uid")
	if !ok {
		return AccessClaims{}, ErrInvalidToken
	}
	sessionID, ok := stringClaim(claims, "sid")
	if !ok {
		return AccessClaims{}, ErrInvalidToken
	}

	return AccessClaims{UserID: userID, SessionID: sessionID}, nil
}

// SessionValidator confirms that the session behind a token is still active
// (not revoked by logout, password reset or account deletion).
type SessionValidator interface {
	SessionActive(ctx context.Context, sessionID, userID string) (bool, error)
}

// RequireUser authenticates the request with a Bearer access token. When a
// validator is supplied, revoked sessions are rejected immediately instead of
// waiting for the access token to expire.
func RequireUser(secret []byte, sessions SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token", "code": "unauthorized"})
			return
		}

		claims, err := ParseAccessToken(secret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token", "code": "unauthorized"})
			return
		}

		if sessions != nil {
			active, err := sessions.SessionActive(c.Request.Context(), claims.SessionID, claims.UserID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "could not verify session", "code": "session_check_failed"})
				return
			}
			if !active {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "session expired", "code": "unauthorized"})
				return
			}
		}

		c.Set("userID", claims.UserID)
		c.Set("sessionID", claims.SessionID)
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
