package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterRefillsOverTime(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter := NewRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return now }

	if ok, _ := limiter.Allow("k"); !ok {
		t.Fatal("first request should pass")
	}
	if ok, _ := limiter.Allow("k"); !ok {
		t.Fatal("second request should pass")
	}
	ok, wait := limiter.Allow("k")
	if ok {
		t.Fatal("third request should be limited")
	}
	if wait <= 0 || wait > 30*time.Second {
		t.Fatalf("unexpected wait %s", wait)
	}
	if ok, _ := limiter.Allow("other"); !ok {
		t.Fatal("keys must be isolated")
	}

	now = now.Add(31 * time.Second)
	if ok, _ := limiter.Allow("k"); !ok {
		t.Fatal("token should have been refilled")
	}
}
