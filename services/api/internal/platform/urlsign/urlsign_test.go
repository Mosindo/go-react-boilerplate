package urlsign

import (
	"strconv"
	"testing"
	"time"
)

func TestSignVerify(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	s := New([]byte("a-very-long-test-secret-value-1234567890"), time.Hour)
	s.now = func() time.Time { return now }

	exp, sig := s.Sign("photo-1")
	expRaw := strconv.FormatInt(exp, 10)
	if !s.Verify("photo-1", expRaw, sig) {
		t.Fatal("expected valid signature")
	}
	if s.Verify("photo-2", expRaw, sig) {
		t.Fatal("signature must be bound to the id")
	}
	if s.Verify("photo-1", strconv.FormatInt(exp+1, 10), sig) {
		t.Fatal("signature must be bound to the expiry")
	}
	exp2, sig2 := s.Sign("photo-1")
	if exp2 != exp || sig2 != sig {
		t.Fatal("URLs should be stable within a bucket")
	}
	now = now.Add(3 * time.Hour)
	if s.Verify("photo-1", expRaw, sig) {
		t.Fatal("expired signature must be rejected")
	}
}
