package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// RateLimiter is a small in-memory fixed-window limiter. It protects against
// brute force and automated abuse on a single instance; a multi-instance
// deployment should put a shared limiter (reverse proxy, Redis) in front.
type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]*bucket
	now     func() time.Time
}

type bucket struct {
	count   int
	resetAt time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{limit: limit, window: window, buckets: map[string]*bucket{}, now: time.Now}
	go rl.janitor()
	return rl
}

// Allow records a hit for key and reports whether it is within the limit,
// plus the time until the window resets.
func (rl *RateLimiter) Allow(key string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := rl.now()
	b, ok := rl.buckets[key]
	if !ok || now.After(b.resetAt) {
		b = &bucket{resetAt: now.Add(rl.window)}
		rl.buckets[key] = b
	}
	b.count++
	return b.count <= rl.limit, b.resetAt.Sub(now)
}

func (rl *RateLimiter) janitor() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		rl.mu.Lock()
		now := rl.now()
		for key, b := range rl.buckets {
			if now.After(b.resetAt) {
				delete(rl.buckets, key)
			}
		}
		rl.mu.Unlock()
	}
}

// ByIP limits by client IP (use for unauthenticated endpoints).
func (rl *RateLimiter) ByIP(scope string) gin.HandlerFunc {
	return rl.handler(func(c *gin.Context) string { return scope + ":ip:" + c.ClientIP() })
}

// ByUser limits by authenticated user (must run after RequireUser).
func (rl *RateLimiter) ByUser(scope string) gin.HandlerFunc {
	return rl.handler(func(c *gin.Context) string { return scope + ":user:" + httpx.UserID(c) })
}

func (rl *RateLimiter) handler(key func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, retryAfter := rl.Allow(key(c))
		if !ok {
			c.Header("Retry-After", strconv.Itoa(int(retryAfter.Seconds())+1))
			httpx.Error(c, http.StatusTooManyRequests, "rate_limited", "too many requests, please slow down")
			return
		}
		c.Next()
	}
}
