package safety

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateReport(t *testing.T) {
	if err := ValidateReport("a", "b", "harassment", "details"); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if err := ValidateReport("a", "a", "spam", ""); !errors.Is(err, ErrSelfAction) {
		t.Fatalf("expected self action, got %v", err)
	}
	if err := ValidateReport("a", "b", "because", ""); !errors.Is(err, ErrInvalidReason) {
		t.Fatalf("expected invalid reason, got %v", err)
	}
	if err := ValidateReport("a", "b", "other", strings.Repeat("x", 1001)); !errors.Is(err, ErrDetailsLong) {
		t.Fatalf("expected details too long, got %v", err)
	}
}
