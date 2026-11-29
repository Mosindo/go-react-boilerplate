package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterWindow(t *testing.T) {
	current := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := NewRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return current }

	for i := 0; i < 2; i++ {
		if ok, _ := limiter.Allow("k"); !ok {
			t.Fatalf("hit %d should be allowed", i+1)
		}
	}
	if ok, retry := limiter.Allow("k"); ok || retry <= 0 {
		t.Fatalf("third hit should be limited with a retry delay, got ok=%v retry=%v", ok, retry)
	}
	if ok, _ := limiter.Allow("other"); !ok {
		t.Fatal("keys must be isolated")
	}

	current = current.Add(61 * time.Second)
	if ok, _ := limiter.Allow("k"); !ok {
		t.Fatal("window should reset")
	}
}
