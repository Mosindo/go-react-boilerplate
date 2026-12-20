// Package ratelimit provides an in-memory fixed-window rate limiter middleware.
//
// It is intentionally simple and process-local. Running several API replicas
// multiplies the effective limits; move the counters to a shared store
// (Redis, Postgres) if the API is scaled horizontally.
package ratelimit

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"example.com/api/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type window struct {
	start time.Time
	count int
}

// Limiter counts requests per key within fixed windows.
type Limiter struct {
	mu      sync.Mutex
	limit   int
	period  time.Duration
	windows map[string]*window
	now     func() time.Time
	sweeps  int
}

// New creates a limiter allowing `limit` events per `period` for each key.
func New(limit int, period time.Duration) *Limiter {
	return &Limiter{
		limit:   limit,
		period:  period,
		windows: make(map[string]*window),
		now:     time.Now,
	}
}

// Allow records an event for key and reports whether it is allowed. When it
// is not, the returned duration is the time until the window resets.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweeps++
	if l.sweeps >= 1024 {
		l.sweeps = 0
		for k, w := range l.windows {
			if now.Sub(w.start) >= l.period {
				delete(l.windows, k)
			}
		}
	}

	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) >= l.period {
		l.windows[key] = &window{start: now, count: 1}
		return true, 0
	}
	if w.count >= l.limit {
		return false, l.period - now.Sub(w.start)
	}
	w.count++
	return true, 0
}

// KeyFunc extracts the rate-limit key from a request.
type KeyFunc func(c *gin.Context) string

// ByIP keys requests by client IP (respecting the router's trusted proxies).
func ByIP(c *gin.Context) string {
	return "ip:" + c.ClientIP()
}

// ByUser keys requests by authenticated user, falling back to IP.
func ByUser(c *gin.Context) string {
	if id := httpx.UserID(c); id != "" {
		return "user:" + id
	}
	return ByIP(c)
}

// Middleware rejects requests over the limit with 429 and a Retry-After header.
func Middleware(l *Limiter, key KeyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, retryAfter := l.Allow(key(c))
		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			httpx.Fail(c, http.StatusTooManyRequests, httpx.CodeRateLimited, "Too many requests. Please slow down.")
			return
		}
		c.Next()
	}
}
