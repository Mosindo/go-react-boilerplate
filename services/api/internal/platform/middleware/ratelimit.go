package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

// RateLimiter is an in-memory token bucket keyed by an arbitrary string (IP, user id...).
// It protects a single API instance; put a shared limiter (e.g. at the proxy) in front of
// horizontally scaled deployments.
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	capacity float64
	refill   float64 // tokens per second
	now      func() time.Time
	lastGC   time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter allows `limit` requests per `window` with bursts up to `limit`.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets:  make(map[string]*bucket),
		capacity: float64(limit),
		refill:   float64(limit) / window.Seconds(),
		now:      time.Now,
	}
}

// Allow consumes one token for key. When refused it returns the wait before the next token.
func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.collectGarbage(now)

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.capacity, last: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens = math.Min(l.capacity, b.tokens+elapsed*l.refill)
	b.last = now

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / l.refill * float64(time.Second))
	return false, wait
}

func (l *RateLimiter) collectGarbage(now time.Time) {
	if now.Sub(l.lastGC) < time.Minute {
		return
	}
	l.lastGC = now
	fullAfter := time.Duration(l.capacity / l.refill * float64(time.Second))
	for key, b := range l.buckets {
		if now.Sub(b.last) > fullAfter {
			delete(l.buckets, key)
		}
	}
}

// RateLimitByIP limits unauthenticated endpoints per client IP.
func RateLimitByIP(limiter *RateLimiter, scope string) gin.HandlerFunc {
	return rateLimit(limiter, func(c *gin.Context) string { return scope + ":" + c.ClientIP() })
}

// RateLimitByUser limits authenticated endpoints per user. Must run after RequireUser.
func RateLimitByUser(limiter *RateLimiter, scope string) gin.HandlerFunc {
	return rateLimit(limiter, func(c *gin.Context) string { return scope + ":" + httpx.UserID(c) })
}

func rateLimit(limiter *RateLimiter, keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, wait := limiter.Allow(keyFn(c))
		if !allowed {
			seconds := int(math.Ceil(wait.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, httpx.ErrorBody{
				Error: "too many requests, please slow down",
				Code:  "rate_limited",
			})
			return
		}
		c.Next()
	}
}
