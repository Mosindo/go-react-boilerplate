package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterBurstAndRefill(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l := NewRateLimiter(3, time.Minute)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("k"); !ok {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	ok, wait := l.Allow("k")
	if ok {
		t.Fatal("4th request should be limited")
	}
	if wait <= 0 || wait > 21*time.Second {
		t.Fatalf("unexpected wait %s", wait)
	}

	if ok, _ := l.Allow("other"); !ok {
		t.Fatal("keys must be isolated")
	}

	now = now.Add(20 * time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("token should have been refilled after 20s")
	}
	if ok, _ := l.Allow("k"); ok {
		t.Fatal("only one token should have been refilled")
	}
}

func TestRateLimiterSweepsIdleBuckets(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l := NewRateLimiter(2, time.Second)
	l.now = func() time.Time { return now }
	l.Allow("a")
	l.Allow("b")
	now = now.Add(2 * time.Minute)
	l.Allow("c")
	if _, exists := l.buckets["a"]; exists {
		t.Fatal("idle bucket should have been swept")
	}
}

func TestIPKeyGroupsIPv6Subscribers(t *testing.T) {
	if ipKey("2001:db8:1:2::1") != ipKey("2001:db8:1:2:ffff::9") {
		t.Fatal("addresses of the same /64 must share a bucket")
	}
	if ipKey("2001:db8:1:2::1") == ipKey("2001:db8:1:3::1") {
		t.Fatal("different /64 must not share a bucket")
	}
	if ipKey("::ffff:192.0.2.1") != "192.0.2.1" || ipKey("192.0.2.1") == ipKey("192.0.2.2") {
		t.Fatal("IPv4 addresses must keep one bucket each")
	}
}
