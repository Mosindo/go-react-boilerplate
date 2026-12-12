package profiles

import (
	"errors"
	"testing"
	"time"
)

func TestAgeOn(t *testing.T) {
	birth := time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC)
	cases := map[time.Time]int{
		time.Date(2018, 6, 14, 0, 0, 0, 0, time.UTC): 17,
		time.Date(2018, 6, 15, 0, 0, 0, 0, time.UTC): 18,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC):  25,
	}
	for now, want := range cases {
		if got := AgeOn(birth, now); got != want {
			t.Errorf("AgeOn(%v) = %d, want %d", now, got, want)
		}
	}
}

func TestParseBirthdateEnforcesAdultAge(t *testing.T) {
	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	if _, err := ParseBirthdate("2008-12-13", now); !errors.Is(err, ErrUnderage) {
		t.Fatalf("expected underage error, got %v", err)
	}
	if _, err := ParseBirthdate("2008-12-12", now); err != nil {
		t.Fatalf("18th birthday should be accepted: %v", err)
	}
	if _, err := ParseBirthdate("1900-01-01", now); !errors.Is(err, ErrInvalidAge) {
		t.Fatalf("expected invalid age, got %v", err)
	}
	for _, raw := range []string{"", "12/01/1990", "1990-02-30", "2030-01-01"} {
		if _, err := ParseBirthdate(raw, now); err == nil {
			t.Fatalf("expected %q to be rejected", raw)
		}
	}
}

func TestNormalizeFirstName(t *testing.T) {
	valid := map[string]string{"  Zoé ": "Zoé", "Jean  Luc": "Jean Luc", "O'Neil": "O'Neil", "Anne-Sophie": "Anne-Sophie"}
	for in, want := range valid {
		got, err := NormalizeFirstName(in)
		if err != nil || got != want {
			t.Errorf("NormalizeFirstName(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "   ", "call me 0612345678", "bob@mail.com", "https://x.y", "AVeryLongFirstNameThatGoesBeyondFortyCharacters"} {
		if _, err := NormalizeFirstName(in); err == nil {
			t.Errorf("expected %q to be rejected", in)
		}
	}
}

func TestNormalizePreferences(t *testing.T) {
	p, err := NormalizePreferences(Preferences{InterestedIn: []string{"Woman", "woman", "man"}, MinAge: 25, MaxAge: 35, MaxDistanceKm: 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.InterestedIn) != 2 || p.InterestedIn[0] != "man" || p.InterestedIn[1] != "woman" {
		t.Fatalf("unexpected genders %v", p.InterestedIn)
	}
	invalid := []Preferences{
		{InterestedIn: nil, MinAge: 20, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"robot"}, MinAge: 20, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 17, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 40, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 20, MaxAge: 30, MaxDistanceKm: 0},
		{InterestedIn: []string{"man"}, MinAge: 20, MaxAge: 30, MaxDistanceKm: 501},
	}
	for _, in := range invalid {
		if _, err := NormalizePreferences(in); err == nil {
			t.Errorf("expected %+v to be rejected", in)
		}
	}
}

func TestDefaultPreferences(t *testing.T) {
	p := DefaultPreferences(20)
	if p.MinAge != 18 || p.MaxAge != 28 || len(p.InterestedIn) != 3 {
		t.Fatalf("unexpected defaults %+v", p)
	}
	p = DefaultPreferences(97)
	if p.MaxAge != 100 {
		t.Fatalf("max age should be capped, got %d", p.MaxAge)
	}
}

func TestNormalizeInterestIDs(t *testing.T) {
	ids, err := NormalizeInterestIDs([]int{3, 3, 1})
	if err != nil || len(ids) != 2 {
		t.Fatalf("unexpected %v %v", ids, err)
	}
	if _, err := NormalizeInterestIDs([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}); !errors.Is(err, ErrTooManyInterests) {
		t.Fatalf("expected too many interests, got %v", err)
	}
	if _, err := NormalizeInterestIDs([]int{0}); !errors.Is(err, ErrUnknownInterest) {
		t.Fatalf("expected unknown interest, got %v", err)
	}
}

func TestNormalizeTextStripsControlCharacters(t *testing.T) {
	got, err := NormalizeText("  hello\x00 world\nline2 ", 50, ErrBioTooLong)
	if err != nil || got != "hello world\nline2" {
		t.Fatalf("got %q %v", got, err)
	}
	if _, err := NormalizeText("ééé", 2, ErrBioTooLong); !errors.Is(err, ErrBioTooLong) {
		t.Fatalf("expected too long, got %v", err)
	}
}
