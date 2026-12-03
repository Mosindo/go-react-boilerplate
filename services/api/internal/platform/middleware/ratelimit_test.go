package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rl := NewRateLimiter(2, time.Minute)
	rl.now = func() time.Time { return now }

	if ok, _ := rl.Allow("a"); !ok {
		t.Fatal("first hit should pass")
	}
	if ok, _ := rl.Allow("a"); !ok {
		t.Fatal("second hit should pass")
	}
	if ok, _ := rl.Allow("a"); ok {
		t.Fatal("third hit should be limited")
	}
	if ok, _ := rl.Allow("b"); !ok {
		t.Fatal("other keys must have their own budget")
	}

	now = now.Add(61 * time.Second)
	if ok, _ := rl.Allow("a"); !ok {
		t.Fatal("window reset should allow again")
	}
}
