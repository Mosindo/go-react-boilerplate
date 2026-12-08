package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Limiter is an in-memory token bucket keyed by an arbitrary string (IP, user id).
// It protects a single API instance; behind several replicas, swap it for a
// shared store (e.g. Redis) with the same middleware contract.
type Limiter struct {
	mu        sync.Mutex
	buckets   map[string]*bucket
	ratePerS  float64
	burst     float64
	calls     int
	idleAfter time.Duration
	now       func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewLimiter allows `perMinute` sustained requests with bursts of up to `burst`.
func NewLimiter(perMinute float64, burst int) *Limiter {
	return &Limiter{
		buckets:   make(map[string]*bucket),
		ratePerS:  perMinute / 60.0,
		burst:     float64(burst),
		idleAfter: 15 * time.Minute,
		now:       time.Now,
	}
}

// Allow consumes a token for key and returns whether the call may proceed, and
// if not, how long the caller should wait.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.calls++
	if l.calls%1024 == 0 {
		for k, b := range l.buckets {
			if now.Sub(b.last) > l.idleAfter {
				delete(l.buckets, k)
			}
		}
	}

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens = math.Min(l.burst, b.tokens+elapsed*l.ratePerS)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / l.ratePerS * float64(time.Second))
	return false, wait
}

// RateLimit applies the limiter with a key derived from the request.
// scope namespaces keys so one limiter can serve several routes independently.
func RateLimit(l *Limiter, scope string, key func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, wait := l.Allow(scope + "|" + key(c))
		if !allowed {
			c.Header("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests, please slow down", "code": "rate_limited"})
			return
		}
		c.Next()
	}
}

func KeyByIP(c *gin.Context) string {
	return c.ClientIP()
}

func KeyByUser(c *gin.Context) string {
	if id := c.GetString("userID"); id != "" {
		return id
	}
	return c.ClientIP()
}
