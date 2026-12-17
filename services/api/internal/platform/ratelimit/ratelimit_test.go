package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterBurstThenRefill(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(60, 3) // 1 token per second, burst 3
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("k"); !ok {
			t.Fatalf("expected request %d to be allowed", i)
		}
	}
	ok, wait := l.Allow("k")
	if ok {
		t.Fatal("expected burst to be exhausted")
	}
	if wait <= 0 || wait > time.Second {
		t.Fatalf("unexpected wait %v", wait)
	}

	now = now.Add(1100 * time.Millisecond)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("expected a token after refill")
	}
	if ok, _ := l.Allow("other"); !ok {
		t.Fatal("expected independent keys")
	}
}
