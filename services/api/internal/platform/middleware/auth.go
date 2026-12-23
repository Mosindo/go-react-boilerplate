package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"example.com/api/internal/platform/logger"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid token")

// AccessClaims are the validated claims of an access token.
type AccessClaims struct {
	UserID    string
	SessionID string
	ExpiresAt time.Time
}

// ParseAccessToken strictly validates an HS256 access token: signing method,
// signature, mandatory expiration and required custom claims.
func ParseAccessToken(secret []byte, tokenString string) (AccessClaims, error) {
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

	userID, ok := stringClaim(claims, "uid")
	if !ok {
		return AccessClaims{}, ErrInvalidToken
	}
	sessionID, ok := stringClaim(claims, "sid")
	if !ok {
		return AccessClaims{}, ErrInvalidToken
	}
	if typ, _ := claims["typ"].(string); typ != "access" {
		return AccessClaims{}, ErrInvalidToken
	}
	exp, err := claims.GetExpirationTime()
	if err != nil || exp == nil {
		return AccessClaims{}, ErrInvalidToken
	}
	return AccessClaims{UserID: userID, SessionID: sessionID, ExpiresAt: exp.Time}, nil
}

// SessionChecker reports whether the session behind a token is still live. It
// makes sign-out, password reset and account deletion effective immediately
// instead of when the access token expires.
type SessionChecker func(ctx context.Context, userID, sessionID string) (bool, error)

// Authenticate validates an access token and the session it belongs to. It
// returns ErrInvalidToken when either is no longer valid; any other error is
// an infrastructure failure that says nothing about the token.
func Authenticate(ctx context.Context, secret []byte, active SessionChecker, tokenString string) (AccessClaims, error) {
	claims, err := ParseAccessToken(secret, tokenString)
	if err != nil {
		return AccessClaims{}, err
	}
	ok, err := active(ctx, claims.UserID, claims.SessionID)
	if err != nil {
		return AccessClaims{}, err
	}
	if !ok {
		return AccessClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func RequireUser(secret []byte, active SessionChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token", "code": "unauthorized"})
			return
		}

		claims, err := Authenticate(c.Request.Context(), secret, active, tokenString)
		if err != nil && !errors.Is(err, ErrInvalidToken) {
			// Not a 401: clients would sign the user out on a database hiccup.
			logger.LogHandlerError(c, "auth.session_check", http.StatusServiceUnavailable, err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "service unavailable, please retry", "code": "unavailable"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token", "code": "unauthorized"})
			return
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
