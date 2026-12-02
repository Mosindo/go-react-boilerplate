package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimit describes an allowance of Requests per Window, refilled continuously.
type RateLimit struct {
	Requests int
	Window   time.Duration
}

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimiter is an in-memory token-bucket limiter keyed by authenticated user (or client IP).
// It is per-process: behind several API replicas, put a shared limiter (e.g. at the gateway) in front.
type RateLimiter struct {
	name    string
	limit   RateLimit
	mu      sync.Mutex
	buckets map[string]*bucket
	now     func() time.Time
}

func NewRateLimiter(name string, limit RateLimit) *RateLimiter {
	return &RateLimiter{name: name, limit: limit, buckets: make(map[string]*bucket), now: time.Now}
}

// Allow consumes one token for key and reports whether the call may proceed and, if not,
// how long until a token becomes available.
func (rl *RateLimiter) Allow(key string) (bool, time.Duration) {
	if rl == nil || rl.limit.Requests <= 0 || rl.limit.Window <= 0 {
		return true, 0
	}
	rate := float64(rl.limit.Requests) / rl.limit.Window.Seconds()
	capacity := float64(rl.limit.Requests)
	now := rl.now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	if len(rl.buckets) > 50_000 {
		rl.sweep(now)
	}

	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: capacity, lastSeen: now}
		rl.buckets[key] = b
	} else {
		elapsed := now.Sub(b.lastSeen).Seconds()
		b.tokens = math.Min(capacity, b.tokens+elapsed*rate)
		b.lastSeen = now
	}

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / rate * float64(time.Second))
	return false, wait
}

func (rl *RateLimiter) sweep(now time.Time) {
	for key, b := range rl.buckets {
		if now.Sub(b.lastSeen) > rl.limit.Window {
			delete(rl.buckets, key)
		}
	}
}

// Middleware enforces the limiter. Requests are keyed by user id when authenticated,
// otherwise by client IP (see TRUSTED_PROXIES for how the IP is derived).
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetString("userID")
		if key == "" {
			key = "ip:" + c.ClientIP()
		}
		allowed, wait := rl.Allow(rl.name + ":" + key)
		if !allowed {
			seconds := int(math.Ceil(wait.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Trop de requêtes. Réessayez dans quelques instants.",
				"code":  "rate_limited",
			})
			return
		}
		c.Next()
	}
}
