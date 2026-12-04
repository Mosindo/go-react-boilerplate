package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterBurstAndRefill(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(3, 3*time.Second)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("k"); !ok {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	ok, wait := l.Allow("k")
	if ok || wait <= 0 {
		t.Fatal("4th request should be throttled with a positive wait")
	}
	if ok, _ := l.Allow("other"); !ok {
		t.Fatal("keys must be independent")
	}

	now = now.Add(time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("one token should be refilled after one second")
	}
	if ok, _ := l.Allow("k"); ok {
		t.Fatal("only one token should have been refilled")
	}
}

func TestLimiterSweepsIdleBuckets(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(2, time.Second)
	l.now = func() time.Time { return now }
	l.Allow("a")
	now = now.Add(2 * time.Minute)
	l.Allow("b")
	if _, ok := l.buckets["a"]; ok {
		t.Fatal("idle bucket should have been swept")
	}
}

func TestIPKeyGroupsIPv6By64(t *testing.T) {
	if IPKey("2001:db8:1:2:aaaa::1") != IPKey("2001:db8:1:2:bbbb::9") {
		t.Fatal("addresses of the same /64 must share a key")
	}
	if IPKey("2001:db8:1:3::1") == IPKey("2001:db8:1:2::1") {
		t.Fatal("different /64 must not share a key")
	}
	if IPKey("192.0.2.10") != "192.0.2.10" {
		t.Fatal("IPv4 must be kept as-is")
	}
}
