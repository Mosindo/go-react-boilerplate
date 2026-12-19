package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterWindow(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rl := &RateLimiter{limit: 2, window: time.Minute, buckets: map[string]*bucket{}, now: func() time.Time { return now }}

	for i := 0; i < 2; i++ {
		if ok, _ := rl.Allow("k"); !ok {
			t.Fatalf("hit %d should be allowed", i+1)
		}
	}
	if ok, _ := rl.Allow("k"); ok {
		t.Fatal("third hit should be limited")
	}
	if ok, _ := rl.Allow("other"); !ok {
		t.Fatal("keys must be independent")
	}
	now = now.Add(61 * time.Second)
	if ok, _ := rl.Allow("k"); !ok {
		t.Fatal("hit after window reset should be allowed")
	}
}
