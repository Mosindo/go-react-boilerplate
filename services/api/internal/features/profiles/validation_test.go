package profiles

import (
	"errors"
	"testing"
	"time"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func TestParseBirthdateEnforcesAdults(t *testing.T) {
	if _, err := ParseBirthdate("2008-06-15", now); err != nil {
		t.Fatalf("18th birthday today should be accepted: %v", err)
	}
	if _, err := ParseBirthdate("2008-06-16", now); !errors.Is(err, ErrUnderage) {
		t.Fatalf("17 years old must be rejected, got %v", err)
	}
	if _, err := ParseBirthdate("1900-01-01", now); !errors.Is(err, ErrInvalidBirthdate) {
		t.Fatalf("implausible age must be rejected, got %v", err)
	}
	for _, bad := range []string{"15/06/1990", "1990-02-30", "", "2030-01-01"} {
		if _, err := ParseBirthdate(bad, now); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestAgeAt(t *testing.T) {
	b := time.Date(1990, 6, 16, 0, 0, 0, 0, time.UTC)
	if got := AgeAt(b, now); got != 35 {
		t.Fatalf("expected 35, got %d", got)
	}
}

func TestValidateFirstName(t *testing.T) {
	for _, ok := range []string{"Léa", "Jean-Marc", "  Anne   Sophie ", "O'Neil", "Zoë"} {
		if _, err := ValidateFirstName(ok); err != nil {
			t.Errorf("expected %q to be valid", ok)
		}
	}
	for _, bad := range []string{"", "   ", "<script>", "R2D2", "a@b", "Abcdefghijklmnopqrstuvwxyzabcdefghijklmnop"} {
		if _, err := ValidateFirstName(bad); err == nil {
			t.Errorf("expected %q to be invalid", bad)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	ok := UpdatePreferencesRequest{InterestedIn: []string{"woman", "woman", "man"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30}
	p, err := ValidatePreferences(ok)
	if err != nil || len(p.InterestedIn) != 2 {
		t.Fatalf("unexpected %v %v", p, err)
	}
	bad := []UpdatePreferencesRequest{
		{InterestedIn: []string{}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"robot"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 0},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 501},
	}
	for i, b := range bad {
		if _, err := ValidatePreferences(b); err == nil {
			t.Errorf("case %d should be invalid", i)
		}
	}
}

func TestValidateLocationRounds(t *testing.T) {
	lat, lng, err := ValidateLocation(48.856613, 2.352222)
	if err != nil || lat != 48.86 || lng != 2.35 {
		t.Fatalf("got %v %v %v", lat, lng, err)
	}
	if _, _, err := ValidateLocation(91, 0); err == nil {
		t.Fatal("expected invalid latitude")
	}
}

func TestValidateInterestIDs(t *testing.T) {
	ids, err := ValidateInterestIDs([]int{1, 2, 2, 3})
	if err != nil || len(ids) != 3 {
		t.Fatalf("got %v %v", ids, err)
	}
	if _, err := ValidateInterestIDs([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}); !errors.Is(err, ErrTooManyInterests) {
		t.Fatalf("expected ErrTooManyInterests, got %v", err)
	}
}

func TestCleanTextStripsControlChars(t *testing.T) {
	out, err := cleanText("  Hello\x00 world\n\n\n\nbye  ", 100, true)
	if err != nil || out != "Hello  world\n\nbye" {
		t.Fatalf("got %q %v", out, err)
	}
}

func TestMissingFields(t *testing.T) {
	g := "woman"
	b := now
	if m := missingFields(storedProfile{FirstName: "Léa", Gender: &g, Birthdate: &b}, 1); len(m) != 0 {
		t.Fatalf("expected complete, missing %v", m)
	}
	if m := missingFields(storedProfile{}, 0); len(m) != 4 {
		t.Fatalf("expected 4 missing, got %v", m)
	}
}
