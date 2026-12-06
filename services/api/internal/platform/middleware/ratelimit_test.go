package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterRefills(t *testing.T) {
	now := time.Unix(0, 0)
	limiter := NewRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("a") || !limiter.Allow("a") {
		t.Fatal("expected burst of 2 to be allowed")
	}
	if limiter.Allow("a") {
		t.Fatal("expected third request to be limited")
	}
	if !limiter.Allow("b") {
		t.Fatal("expected other keys to be independent")
	}

	now = now.Add(30 * time.Second)
	if !limiter.Allow("a") {
		t.Fatal("expected one token to be refilled after half the window")
	}
	if limiter.Allow("a") {
		t.Fatal("expected bucket to be empty again")
	}
}
