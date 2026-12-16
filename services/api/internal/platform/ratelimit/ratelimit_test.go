package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l := New(2, time.Minute)
	l.now = func() time.Time { return now }

	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("first hit should pass")
	}
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("second hit should pass")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("third hit should be limited")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("other keys are independent")
	}

	now = now.Add(61 * time.Second)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("window should reset")
	}
}
