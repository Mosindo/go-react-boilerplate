// Package ratelimit implements an in-memory token bucket limiter keyed by an
// arbitrary string (client IP, user id, email...). It protects a single API
// instance; a multi-instance deployment should front it with a shared limiter
// (reverse proxy or Redis) as documented in the README.
package ratelimit

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	tokens   float64
	updated  time.Time
	lastSeen time.Time
}

type Limiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     float64 // tokens per second
	burst    float64
	now      func() time.Time
	maxKeys  int
	lastScan time.Time
}

// New creates a limiter allowing `events` per `per` with a burst of `burst`.
func New(events int, per time.Duration, burst int) *Limiter {
	return &Limiter{
		buckets: make(map[string]*bucket),
		rate:    float64(events) / per.Seconds(),
		burst:   float64(burst),
		now:     time.Now,
		maxKeys: 100_000,
	}
}

// Allow consumes one token for key and reports whether the event may proceed.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.evictIdle(now)

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, updated: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.updated).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
		b.updated = now
	}
	b.lastSeen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// evictIdle drops buckets that have fully refilled, at most once a minute or
// when the map grows too large. Caller must hold the lock.
func (l *Limiter) evictIdle(now time.Time) {
	if now.Sub(l.lastScan) < time.Minute && len(l.buckets) < l.maxKeys {
		return
	}
	l.lastScan = now
	fullAfter := time.Duration(l.burst/l.rate*float64(time.Second)) + time.Second
	for key, b := range l.buckets {
		if now.Sub(b.lastSeen) > fullAfter {
			delete(l.buckets, key)
		}
	}
}

// Middleware rejects requests with 429 when the limiter denies the key
// returned by keyFn. An empty key bypasses the limiter.
func Middleware(l *Limiter, scope string, keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFn(c)
		if key != "" && !l.Allow(scope+":"+key) {
			c.Header("Retry-After", "60")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests, please slow down",
				"code":  "rate_limited",
			})
			return
		}
		c.Next()
	}
}

// ByIP keys requests by client IP (honouring only trusted proxies).
func ByIP(c *gin.Context) string { return c.ClientIP() }

// ByUser keys requests by authenticated user id.
func ByUser(c *gin.Context) string { return c.GetString("userID") }
