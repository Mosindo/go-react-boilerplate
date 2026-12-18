package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllowsBurstThenBlocksThenRefills(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(3, time.Minute)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("k"); !ok {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	ok, retry := l.Allow("k")
	if ok {
		t.Fatal("4th request should be blocked")
	}
	if retry <= 0 || retry > 21*time.Second {
		t.Fatalf("unexpected retry-after %s", retry)
	}
	if ok, _ := l.Allow("other"); !ok {
		t.Fatal("keys must be independent")
	}

	now = now.Add(20 * time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("token should have refilled after 20s")
	}
}
