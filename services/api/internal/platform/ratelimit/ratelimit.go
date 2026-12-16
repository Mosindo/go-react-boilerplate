// Package ratelimit provides a small in-memory fixed-window limiter used to
// protect sensitive endpoints (auth, swipes, messages, uploads, reports).
//
// It is per-process: when running several API replicas behind a load balancer,
// put an edge rate limiter in front as well.
package ratelimit

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type window struct {
	count   int
	resetAt time.Time
}

// Limiter counts hits per key inside a fixed time window.
type Limiter struct {
	mu        sync.Mutex
	limit     int
	period    time.Duration
	hits      map[string]*window
	now       func() time.Time
	lastSweep time.Time
}

func New(limit int, period time.Duration) *Limiter {
	return &Limiter{
		limit:  limit,
		period: period,
		hits:   make(map[string]*window),
		now:    time.Now,
	}
}

// Allow records a hit for key and reports whether it is within the limit,
// plus the time until the window resets.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if now.Sub(l.lastSweep) > l.period {
		for k, w := range l.hits {
			if now.After(w.resetAt) {
				delete(l.hits, k)
			}
		}
		l.lastSweep = now
	}

	w, ok := l.hits[key]
	if !ok || now.After(w.resetAt) {
		w = &window{resetAt: now.Add(l.period)}
		l.hits[key] = w
	}
	w.count++
	return w.count <= l.limit, w.resetAt.Sub(now)
}

// KeyFunc derives the bucket key for a request.
type KeyFunc func(c *gin.Context) string

// ByIP buckets by client IP (honours TRUSTED_PROXIES via gin).
func ByIP(c *gin.Context) string {
	return "ip:" + c.ClientIP()
}

// ByUser buckets by authenticated user, falling back to IP.
func ByUser(c *gin.Context) string {
	if userID := c.GetString("userID"); userID != "" {
		return "user:" + userID
	}
	return ByIP(c)
}

// Middleware rejects requests above the limit with 429 and Retry-After.
func Middleware(l *Limiter, name string, key KeyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter := l.Allow(name + "|" + key(c))
		if !allowed {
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
