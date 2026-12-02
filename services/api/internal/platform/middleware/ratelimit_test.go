package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterRefills(t *testing.T) {
	now := time.Unix(0, 0)
	rl := NewRateLimiter("test", RateLimit{Requests: 2, Window: 2 * time.Second})
	rl.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		if ok, _ := rl.Allow("k"); !ok {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	ok, wait := rl.Allow("k")
	if ok {
		t.Fatalf("third request should be limited")
	}
	if wait <= 0 || wait > time.Second {
		t.Fatalf("unexpected wait %v", wait)
	}
	if ok, _ := rl.Allow("other"); !ok {
		t.Fatalf("other keys must have their own bucket")
	}

	now = now.Add(time.Second)
	if ok, _ := rl.Allow("k"); !ok {
		t.Fatalf("bucket should refill after one second")
	}
}

func TestRateLimiterDisabled(t *testing.T) {
	rl := NewRateLimiter("off", RateLimit{})
	for i := 0; i < 100; i++ {
		if ok, _ := rl.Allow("k"); !ok {
			t.Fatalf("disabled limiter must allow everything")
		}
	}
}
