package profiles

import (
	"errors"
	"testing"
	"time"
)

var today = time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)

func TestAgeOn(t *testing.T) {
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18},
		{"2008-06-16", 17},
		{"1990-01-01", 36},
		{"2000-02-29", 26},
	}
	for _, c := range cases {
		b, _ := time.Parse("2006-01-02", c.birth)
		if got := AgeOn(b, today); got != c.want {
			t.Errorf("AgeOn(%s) = %d, want %d", c.birth, got, c.want)
		}
	}
}

func TestParseBirthdateEnforcesAdults(t *testing.T) {
	if _, err := ParseBirthdate("2008-06-15", today); err != nil {
		t.Fatalf("18 today must be accepted: %v", err)
	}
	if _, err := ParseBirthdate("2008-06-16", today); !errors.Is(err, ErrTooYoung) {
		t.Fatalf("17 must be rejected with ErrTooYoung, got %v", err)
	}
	for _, bad := range []string{"", "15/06/1990", "2030-01-01", "1890-01-01", "1990-02-30"} {
		if _, err := ParseBirthdate(bad, today); !errors.Is(err, ErrInvalidBirthdate) {
			t.Errorf("ParseBirthdate(%q) should be invalid, got %v", bad, err)
		}
	}
}

func TestNormalizeFirstName(t *testing.T) {
	ok := map[string]string{"  Chloé ": "Chloé", "Jean-Luc": "Jean-Luc", "Anne  Marie": "Anne Marie", "D'Arcy": "D'Arcy"}
	for in, want := range ok {
		got, err := NormalizeFirstName(in)
		if err != nil || got != want {
			t.Errorf("NormalizeFirstName(%q) = %q, %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "   ", "<script>", "Bob123", "--", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		if _, err := NormalizeFirstName(bad); err == nil {
			t.Errorf("NormalizeFirstName(%q) should fail", bad)
		}
	}
}

func TestNormalizeText(t *testing.T) {
	got, ok := NormalizeText("  hello\x00 world\n ", 20)
	if !ok || got != "hello world" {
		t.Fatalf("got %q %v", got, ok)
	}
	if _, ok := NormalizeText("abcdef", 5); ok {
		t.Fatal("expected length check to fail")
	}
}

func TestNormalizeInterests(t *testing.T) {
	got, err := NormalizeInterests([]string{"Music", "music", " travel ", ""})
	if err != nil || len(got) != 2 || got[0] != "music" || got[1] != "travel" {
		t.Fatalf("got %v %v", got, err)
	}
	if _, err := NormalizeInterests([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}); !errors.Is(err, ErrTooManyInterests) {
		t.Fatalf("expected ErrTooManyInterests, got %v", err)
	}
}

func TestNormalizePreferences(t *testing.T) {
	p, err := NormalizePreferences(PreferencesInput{InterestedIn: []string{"woman", "WOMAN", "man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30})
	if err != nil || len(p.InterestedIn) != 2 {
		t.Fatalf("got %+v %v", p, err)
	}
	bad := []PreferencesInput{
		{InterestedIn: []string{"robot"}, MinAge: 18, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 17, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 30, MaxAge: 25, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 18, MaxAge: 30, MaxDistanceKm: 0},
		{InterestedIn: []string{"man"}, MinAge: 18, MaxAge: 30, MaxDistanceKm: 501},
		{InterestedIn: []string{}, MinAge: 18, MaxAge: 30, MaxDistanceKm: 10},
	}
	for _, in := range bad {
		if _, err := NormalizePreferences(in); !errors.Is(err, ErrInvalidPreferences) {
			t.Errorf("NormalizePreferences(%+v) should fail, got %v", in, err)
		}
	}
}
