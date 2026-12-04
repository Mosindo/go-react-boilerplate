// Package ratelimit provides an in-memory token-bucket limiter and Gin
// middleware. It protects a single API instance; behind several replicas, put
// a shared limiter (e.g. at the reverse proxy) in front as well.
package ratelimit

import (
	"math"
	"net"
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

// Limiter allows `burst` events immediately, refilled at `burst` per `per`.
type Limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	burst     float64
	perSecond float64
	now       func() time.Time
	lastSweep time.Time
}

func New(burst int, per time.Duration) *Limiter {
	return &Limiter{
		buckets:   make(map[string]*bucket),
		burst:     float64(burst),
		perSecond: float64(burst) / per.Seconds(),
		now:       time.Now,
	}
}

// Allow consumes one token for key. When refused it returns the wait time.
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
	wait := time.Duration((1 - b.tokens) / l.perSecond * float64(time.Second))
	return false, wait
}

// sweep drops buckets that are full again so memory stays bounded.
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

// KeyFunc extracts the identity a limit applies to.
type KeyFunc func(c *gin.Context) string

// ByIP keys requests by client IP (see TRUSTED_PROXIES for proxy handling).
// IPv6 clients are keyed by their /64 prefix: a single host usually owns a
// whole /64, so keying by full address would make limits trivial to bypass.
func ByIP(c *gin.Context) string { return "ip:" + IPKey(c.ClientIP()) }

// IPKey normalises an IP for rate limiting (IPv4 as-is, IPv6 as its /64).
func IPKey(raw string) string {
	ip := net.ParseIP(raw)
	if ip == nil {
		return raw
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}

// ByUser keys requests by authenticated user, falling back to IP.
func ByUser(c *gin.Context) string {
	if id := c.GetString("userID"); id != "" {
		return "user:" + id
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
				"error": "Trop de tentatives. Réessayez dans quelques instants.",
				"code":  "rate_limited",
			})
			return
		}
		c.Next()
	}
}

// Policy builds per-route limiters. Integration tests disable it so that many
// accounts can be created from the same test client IP.
type Policy struct {
	Disabled bool
}

func (p Policy) Limit(burst int, per time.Duration, key KeyFunc) gin.HandlerFunc {
	if p.Disabled {
		return func(c *gin.Context) { c.Next() }
	}
	return Middleware(New(burst, per), key)
}
