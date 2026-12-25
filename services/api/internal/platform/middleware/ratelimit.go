package middleware

import (
	"math"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter is an in-memory token-bucket limiter keyed by an arbitrary
// string (client IP, user id...). It is process-local: when running several
// API replicas, put a shared limiter (reverse proxy or Redis) in front.
type RateLimiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	rate      float64 // tokens per second
	burst     float64
	now       func() time.Time
	lastSweep time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter allows `requests` events per `per` window with bursts up to
// `requests`.
func NewRateLimiter(requests int, per time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*bucket),
		rate:    float64(requests) / per.Seconds(),
		burst:   float64(requests),
		now:     time.Now,
	}
}

// Allow consumes one token for key. It returns false and the duration to wait
// when the bucket is empty.
func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}

	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
		b.last = now
	}

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}

	wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	return false, wait
}

// sweep drops buckets that are full again so the map cannot grow forever.
func (l *RateLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	refill := time.Duration(l.burst / l.rate * float64(time.Second))
	for key, b := range l.buckets {
		if now.Sub(b.last) > refill {
			delete(l.buckets, key)
		}
	}
}

// ipKey groups IPv6 clients by /64: a single subscriber usually controls the
// whole prefix and could otherwise use a new address for every request.
func ipKey(raw string) string {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return raw
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return raw
	}
	return prefix.String()
}

// RateLimitByIP limits requests per client IP. scope separates counters of
// different route groups sharing a limiter.
func RateLimitByIP(l *RateLimiter, scope string) gin.HandlerFunc {
	return rateLimit(l, func(c *gin.Context) string { return scope + ":ip:" + ipKey(c.ClientIP()) })
}

// RateLimitByUser limits requests per authenticated user (falls back to IP).
// It must run after RequireUser.
func RateLimitByUser(l *RateLimiter, scope string) gin.HandlerFunc {
	return rateLimit(l, func(c *gin.Context) string {
		if userID := c.GetString("userID"); userID != "" {
			return scope + ":user:" + userID
		}
		return scope + ":ip:" + ipKey(c.ClientIP())
	})
}

func rateLimit(l *RateLimiter, keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, wait := l.Allow(keyFn(c))
		if !ok {
			seconds := int(math.Ceil(wait.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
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
