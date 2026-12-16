package profiles

import (
	"testing"
	"time"
)

func TestAge(t *testing.T) {
	birth := time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC)
	if got := Age(birth, time.Date(2026, 6, 14, 0, 0, 0, 0, time.UTC)); got != 25 {
		t.Fatalf("day before birthday: got %d", got)
	}
	if got := Age(birth, time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)); got != 26 {
		t.Fatalf("on birthday: got %d", got)
	}
}

func TestParseBirthdateEnforcesAdulthood(t *testing.T) {
	now := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	if _, err := ParseBirthdate("2008-12-17", now); err != ErrUnderage {
		t.Fatalf("17-year-old must be rejected, got %v", err)
	}
	if _, err := ParseBirthdate("2008-12-16", now); err != nil {
		t.Fatalf("18th birthday must be accepted: %v", err)
	}
	if _, err := ParseBirthdate("16/12/1990", now); err != ErrInvalidBirthdate {
		t.Fatalf("bad format must be rejected, got %v", err)
	}
	if _, err := ParseBirthdate("1850-01-01", now); err != ErrInvalidBirthdate {
		t.Fatalf("implausible age must be rejected, got %v", err)
	}
}

func TestValidateFirstName(t *testing.T) {
	for _, ok := range []string{"Zoé", "Jean-Luc", "  Anne   Marie ", "O'Neil"} {
		if _, err := ValidateFirstName(ok); err != nil {
			t.Errorf("%q should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "   ", "<script>", "R2D2", "----", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		if _, err := ValidateFirstName(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	if got, _ := ValidateFirstName("  Anne   Marie "); got != "Anne Marie" {
		t.Fatalf("whitespace should be collapsed, got %q", got)
	}
}

func TestNormalizeGendersAndSlugs(t *testing.T) {
	got, err := NormalizeGenders([]string{"Woman", "woman", "nonbinary"})
	if err != nil || len(got) != 2 {
		t.Fatalf("unexpected %v %v", got, err)
	}
	if _, err := NormalizeGenders(nil); err == nil {
		t.Fatal("empty genders must be rejected")
	}
	if _, err := NormalizeGenders([]string{"robot"}); err == nil {
		t.Fatal("unknown gender must be rejected")
	}
	many := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
	if _, err := NormalizeSlugs(many); err == nil {
		t.Fatal("more than 10 interests must be rejected")
	}
}

func TestValidatePreferences(t *testing.T) {
	if _, err := ValidatePreferences(PreferencesRequest{InterestedIn: []string{"man"}, AgeMin: 25, AgeMax: 20, MaxDistanceKm: 10}); err != ErrInvalidAgeRange {
		t.Fatalf("inverted range must be rejected, got %v", err)
	}
	if _, err := ValidatePreferences(PreferencesRequest{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10}); err != ErrInvalidAgeRange {
		t.Fatalf("minors must never be targetable, got %v", err)
	}
	if _, err := ValidatePreferences(PreferencesRequest{InterestedIn: []string{"man"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 0}); err != ErrInvalidDistance {
		t.Fatalf("zero distance must be rejected, got %v", err)
	}
	if _, err := ValidatePreferences(PreferencesRequest{InterestedIn: []string{"man", "woman"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 80}); err != nil {
		t.Fatalf("valid preferences rejected: %v", err)
	}
}

func TestCleanText(t *testing.T) {
	if got := CleanText("  hello\x00world \n"); got != "hello world" {
		t.Fatalf("unexpected %q", got)
	}
}
