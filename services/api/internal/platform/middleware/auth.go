package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// ParseAccessToken validates an HS256 access token (signature, expiry, required claims)
// and returns the user and session ids it carries.
func ParseAccessToken(secret []byte, tokenString string) (userID, sessionID string, err error) {
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method type")
		}
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || !token.Valid {
		return "", "", errors.New("invalid token")
	}

	userID, ok := stringClaim(claims, "uid")
	if !ok {
		return "", "", errors.New("invalid token")
	}
	sessionID, ok = stringClaim(claims, "sid")
	if !ok {
		return "", "", errors.New("invalid token")
	}
	return userID, sessionID, nil
}

// SessionCheck reports whether a session is still active (not revoked, not expired).
type SessionCheck func(ctx context.Context, sessionID, userID string) (bool, error)

// SessionCache memoizes positive session checks for a short TTL so revocation (logout,
// password change/reset, account deletion) takes effect within seconds without a database
// round-trip on every request.
type SessionCache struct {
	check SessionCheck
	ttl   time.Duration
	mu    sync.Mutex
	valid map[string]time.Time
}

func NewSessionCache(check SessionCheck, ttl time.Duration) *SessionCache {
	return &SessionCache{check: check, ttl: ttl, valid: make(map[string]time.Time)}
}

func (s *SessionCache) Active(ctx context.Context, sessionID, userID string) (bool, error) {
	key := sessionID + ":" + userID
	now := time.Now()
	if s.ttl > 0 {
		s.mu.Lock()
		until, ok := s.valid[key]
		s.mu.Unlock()
		if ok && now.Before(until) {
			return true, nil
		}
	}
	ok, err := s.check(ctx, sessionID, userID)
	if err != nil || !ok || s.ttl <= 0 {
		return ok, err
	}
	s.mu.Lock()
	if len(s.valid) > 100_000 {
		for k, until := range s.valid {
			if now.After(until) {
				delete(s.valid, k)
			}
		}
	}
	s.valid[key] = now.Add(s.ttl)
	s.mu.Unlock()
	return true, nil
}

// RequireUser validates the access token and, when sessions is non-nil, that the session
// it belongs to has not been revoked.
func RequireUser(secret []byte, sessions *SessionCache) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentification requise.", "code": "missing_token"})
			return
		}
		userID, sessionID, err := ParseAccessToken(secret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session invalide ou expirée.", "code": "invalid_token"})
			return
		}
		if sessions != nil {
			active, err := sessions.Active(c.Request.Context(), sessionID, userID)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "Service momentanément indisponible.", "code": "unavailable"})
				return
			}
			if !active {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Session révoquée. Reconnectez-vous.", "code": "session_revoked"})
				return
			}
		}
		c.Set("userID", userID)
		c.Set("sessionID", sessionID)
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
