package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter is an in-memory fixed-window limiter. It protects a single API
// instance against brute force and abuse; a multi-instance deployment should
// swap it for a shared store (see README, "Scaling").
type RateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	buckets  map[string]*bucket
	now      func() time.Time
	lastScan time.Time
}

type bucket struct {
	count   int
	resetAt time.Time
}

// NewRateLimiter allows `limit` events per `window` and key.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}
}

// Allow records an event for key and reports whether it is within the limit,
// along with the time until the window resets.
func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if now.Sub(l.lastScan) > l.window {
		for k, b := range l.buckets {
			if now.After(b.resetAt) {
				delete(l.buckets, k)
			}
		}
		l.lastScan = now
	}

	b, ok := l.buckets[key]
	if !ok || now.After(b.resetAt) {
		b = &bucket{resetAt: now.Add(l.window)}
		l.buckets[key] = b
	}
	if b.count >= l.limit {
		return false, b.resetAt.Sub(now)
	}
	b.count++
	return true, b.resetAt.Sub(now)
}

// KeyFunc derives the limiter key from a request.
type KeyFunc func(c *gin.Context) string

// ByIP keys requests by client IP (honouring only trusted proxies).
func ByIP(c *gin.Context) string { return "ip:" + c.ClientIP() }

// ByUser keys requests by authenticated user, falling back to IP.
func ByUser(c *gin.Context) string {
	if id := c.GetString("userID"); id != "" {
		return "user:" + id
	}
	return ByIP(c)
}

// RateLimit returns a middleware enforcing the limiter for the scope.
func RateLimit(l *RateLimiter, scope string, key KeyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, retryAfter := l.Allow(scope + "|" + key(c))
		if !ok {
			seconds := int(retryAfter.Seconds()) + 1
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests, please slow down",
				"code":  "rate_limited",
			})
			return
		}
		c.Next()
	}
}
