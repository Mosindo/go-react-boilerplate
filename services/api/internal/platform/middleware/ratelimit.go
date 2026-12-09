package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter is a fixed-window, in-memory limiter. It protects abuse-prone
// endpoints (login, uploads, reports, messages) on a single API instance; a
// multi-instance deployment should back it with a shared store.
type RateLimiter struct {
	name   string
	limit  int
	window time.Duration

	mu        sync.Mutex
	buckets   map[string]*bucket
	lastSweep time.Time
	now       func() time.Time
}

type bucket struct {
	count   int
	resetAt time.Time
}

func NewRateLimiter(name string, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		name:    name,
		limit:   limit,
		window:  window,
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}
}

// Allow records a hit for key and reports whether it is within the limit,
// along with the time until the window resets.
func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastSweep) > l.window {
		for k, b := range l.buckets {
			if now.After(b.resetAt) {
				delete(l.buckets, k)
			}
		}
		l.lastSweep = now
	}

	b, ok := l.buckets[key]
	if !ok || now.After(b.resetAt) {
		b = &bucket{resetAt: now.Add(l.window)}
		l.buckets[key] = b
	}
	b.count++
	if b.count > l.limit {
		return false, b.resetAt.Sub(now)
	}
	return true, 0
}

// ByIP limits requests per client IP. Only trusted proxies may influence the
// detected IP (see gin.Engine.SetTrustedProxies).
func (l *RateLimiter) ByIP() gin.HandlerFunc {
	return l.handler(func(c *gin.Context) string { return c.ClientIP() })
}

// ByUser limits requests per authenticated user; it must run after
// RequireUser.
func (l *RateLimiter) ByUser() gin.HandlerFunc {
	return l.handler(func(c *gin.Context) string {
		if id := c.GetString("userID"); id != "" {
			return "u:" + id
		}
		return "ip:" + c.ClientIP()
	})
}

func (l *RateLimiter) handler(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, retryAfter := l.Allow(keyFn(c))
		if !ok {
			seconds := int(retryAfter.Seconds()) + 1
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "trop de requêtes, réessayez dans quelques instants",
				"code":  "rate_limited",
			})
			return
		}
		c.Next()
	}
}
