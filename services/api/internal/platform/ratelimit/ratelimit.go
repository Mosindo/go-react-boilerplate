// Package ratelimit provides an in-memory, per-key token bucket limiter used
// to protect sensitive endpoints (auth, swipes, messages, uploads, reports)
// from abuse. It is process-local: when running several API replicas, put a
// shared limiter (e.g. at the reverse proxy) in front as well.
package ratelimit

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// Limiter allows `burst` events immediately, refilled at `burst/per`.
type Limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	burst     float64
	perSecond float64
	now       func() time.Time
	lastSweep time.Time
}

// New builds a limiter allowing `burst` events per `per` window per key.
func New(burst int, per time.Duration) *Limiter {
	if burst <= 0 {
		burst = 1
	}
	if per <= 0 {
		per = time.Minute
	}
	return &Limiter{
		buckets:   make(map[string]*bucket),
		burst:     float64(burst),
		perSecond: float64(burst) / per.Seconds(),
		now:       time.Now,
	}
}

// Allow consumes one token for key. When refused, it also returns how long
// the caller should wait before retrying.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, lastSeen: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.lastSeen).Seconds()
	b.tokens = math.Min(l.burst, b.tokens+elapsed*l.perSecond)
	b.lastSeen = now

	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	missing := 1 - b.tokens
	return false, time.Duration(missing / l.perSecond * float64(time.Second))
}

// sweep drops idle, fully refilled buckets so memory stays bounded.
func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	fullAfter := time.Duration(l.burst / l.perSecond * float64(time.Second))
	for key, b := range l.buckets {
		if now.Sub(b.lastSeen) > fullAfter {
			delete(l.buckets, key)
		}
	}
}

// KeyFunc extracts the rate-limit key from a request.
type KeyFunc func(c *gin.Context) string

// ByIP keys requests by client IP (respecting the router's trusted proxies).
func ByIP(c *gin.Context) string { return "ip:" + c.ClientIP() }

// ByUser keys requests by authenticated user, falling back to IP.
func ByUser(c *gin.Context) string {
	if userID := c.GetString("userID"); userID != "" {
		return "user:" + userID
	}
	return ByIP(c)
}

// Middleware rejects requests over the limit with 429 and Retry-After.
func Middleware(l *Limiter, key KeyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, wait := l.Allow(key(c))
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
