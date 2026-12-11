package profiles

import (
	"errors"
	"testing"
	"time"

	"example.com/api/internal/platform/httpx"
)

func TestAgeOn(t *testing.T) {
	birth := time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC)
	cases := map[time.Time]int{
		time.Date(2018, 6, 14, 0, 0, 0, 0, time.UTC): 17,
		time.Date(2018, 6, 15, 0, 0, 0, 0, time.UTC): 18,
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC):  23,
	}
	for now, want := range cases {
		if got := AgeOn(birth, now); got != want {
			t.Fatalf("AgeOn(%s) = %d, want %d", now.Format("2006-01-02"), got, want)
		}
	}
}

func TestParseBirthdateEnforcesAdults(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	if _, err := ParseBirthdate("2008-12-11", now); err != nil {
		t.Fatalf("18th birthday today must be accepted: %v", err)
	}
	var appErr *httpx.Error
	if _, err := ParseBirthdate("2008-12-12", now); !errors.As(err, &appErr) || appErr.Code != "underage" {
		t.Fatalf("expected underage error, got %v", err)
	}
	if _, err := ParseBirthdate("12/01/1990", now); err == nil {
		t.Fatal("expected invalid format to be rejected")
	}
	if _, err := ParseBirthdate("1900-01-01", now); err == nil {
		t.Fatal("expected implausible age to be rejected")
	}
}

func TestApproximateDistanceKm(t *testing.T) {
	cases := map[float64]int{0: 1, 1.2: 1, 2.4: 2, 9.6: 10, 12.4: 10, 13: 15, 97: 95}
	for in, want := range cases {
		if got := ApproximateDistanceKm(in); got != want {
			t.Fatalf("ApproximateDistanceKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestRoundCoordinate(t *testing.T) {
	if got := RoundCoordinate(48.856614); got != 48.86 {
		t.Fatalf("got %v", got)
	}
	if got := RoundCoordinate(-2.354999); got != -2.35 {
		t.Fatalf("got %v", got)
	}
}

func TestValidateFirstName(t *testing.T) {
	for _, ok := range []string{"Zoé", "Jean-Luc", "N'Golo", "  Anna  "} {
		if _, err := ValidateFirstName(ok); err != nil {
			t.Fatalf("expected %q to be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "   ", "R2D2", "<script>", "a very long first name that keeps going on"} {
		if _, err := ValidateFirstName(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestNormalizeGendersAndInterests(t *testing.T) {
	got, err := NormalizeGenders([]string{"man", "woman", "man"})
	if err != nil || len(got) != 2 || got[0] != "woman" || got[1] != "man" {
		t.Fatalf("unexpected genders %v (%v)", got, err)
	}
	if _, err := NormalizeGenders(nil); err == nil {
		t.Fatal("empty preference must be rejected")
	}
	if _, err := NormalizeGenders([]string{"robot"}); err == nil {
		t.Fatal("unknown gender must be rejected")
	}
	ids, err := NormalizeInterestIDs([]int{3, 3, 4})
	if err != nil || len(ids) != 2 {
		t.Fatalf("unexpected ids %v (%v)", ids, err)
	}
	if _, err := NormalizeInterestIDs([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}); err == nil {
		t.Fatal("more than 10 interests must be rejected")
	}
}

func TestCleanTextStripsControlCharacters(t *testing.T) {
	got, err := CleanText(" hello\x00world\nnext ", 50, "bio", true)
	if err != nil || got != "hello world\nnext" {
		t.Fatalf("unexpected %q (%v)", got, err)
	}
	got, _ = CleanText("a\nb", 50, "city", false)
	if got != "a b" {
		t.Fatalf("newline must be removed for single-line fields, got %q", got)
	}
}
