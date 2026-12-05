package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterAllowsBurstThenRefills(t *testing.T) {
	limiter := NewRateLimiter(3, time.Minute)
	current := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time { return current }

	for i := 0; i < 3; i++ {
		if !limiter.Allow("a") {
			t.Fatalf("expected request %d to be allowed", i)
		}
	}
	if limiter.Allow("a") {
		t.Fatal("expected 4th request to be rate limited")
	}
	if !limiter.Allow("b") {
		t.Fatal("expected other keys to be independent")
	}

	current = current.Add(20 * time.Second)
	if !limiter.Allow("a") {
		t.Fatal("expected one token to be refilled after 20s")
	}
	if limiter.Allow("a") {
		t.Fatal("expected bucket to be empty again")
	}
}

func TestRateLimiterEvictsIdleBuckets(t *testing.T) {
	limiter := NewRateLimiter(1, time.Second)
	current := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time { return current }

	limiter.Allow("a")
	current = current.Add(10 * time.Second)
	limiter.Allow("b")
	if _, ok := limiter.buckets["a"]; ok {
		t.Fatal("expected idle bucket to be evicted")
	}
}
