package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterBurstAndRefill(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(3, time.Minute)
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
		t.Fatalf("unexpected retry wait %s", wait)
	}
	if ok, _ := l.Allow("other"); !ok {
		t.Fatal("keys must be isolated")
	}

	now = now.Add(20 * time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("one token should refill after 20s")
	}
	if ok, _ := l.Allow("k"); ok {
		t.Fatal("only one token should have refilled")
	}
}
