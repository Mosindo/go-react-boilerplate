package profiles

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var refNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func TestAgeOn(t *testing.T) {
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18}, // birthday today
		{"2008-06-16", 17}, // tomorrow
		{"1990-01-01", 36},
		{"2000-12-31", 25},
	}
	for _, tc := range cases {
		b, _ := time.Parse("2006-01-02", tc.birth)
		if got := AgeOn(b, refNow); got != tc.want {
			t.Errorf("AgeOn(%s) = %d, want %d", tc.birth, got, tc.want)
		}
	}
}

func TestParseBirthdateRules(t *testing.T) {
	if _, err := ParseBirthdate("2008-06-16", refNow); !errors.Is(err, ErrUnderage) {
		t.Fatalf("expected underage, got %v", err)
	}
	if _, err := ParseBirthdate("2008-06-15", refNow); err != nil {
		t.Fatalf("18 today must be accepted: %v", err)
	}
	if _, err := ParseBirthdate("2030-01-01", refNow); !errors.Is(err, ErrInvalidBirthdate) {
		t.Fatalf("future date must be rejected, got %v", err)
	}
	if _, err := ParseBirthdate("15/06/1990", refNow); !errors.Is(err, ErrInvalidBirthdate) {
		t.Fatalf("bad format must be rejected, got %v", err)
	}
	if _, err := ParseBirthdate("1850-01-01", refNow); !errors.Is(err, ErrInvalidBirthdate) {
		t.Fatalf("implausible age must be rejected, got %v", err)
	}
}

func TestNormalizeFirstName(t *testing.T) {
	ok := map[string]string{
		"  Zoé ":       "Zoé",
		"Jean-Luc":     "Jean-Luc",
		"Anne   Marie": "Anne Marie",
		"D'Artagnan":   "D'Artagnan",
	}
	for in, want := range ok {
		got, err := NormalizeFirstName(in)
		if err != nil || got != want {
			t.Errorf("NormalizeFirstName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "   ", "<script>", "Bob1", "http://x", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		if _, err := NormalizeFirstName(bad); err == nil {
			t.Errorf("expected %q to be rejected", bad)
		}
	}
}

func TestValidateProfile(t *testing.T) {
	req := UpsertProfileRequest{
		FirstName:   "Léa",
		Birthdate:   "1995-03-10",
		Gender:      " Woman ",
		Bio:         "Hello\n\n\n\nworld\x07",
		InterestIDs: []int{1, 2, 3},
	}
	in, err := ValidateProfile(req, refNow)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if in.Gender != "woman" || in.Bio != "Hello\n\nworld" {
		t.Fatalf("unexpected normalization: %+v", in)
	}

	req.Gender = "robot"
	if _, err := ValidateProfile(req, refNow); !errors.Is(err, ErrInvalidGender) {
		t.Fatalf("expected invalid gender, got %v", err)
	}
	req.Gender = "man"
	req.InterestIDs = []int{1, 1}
	if _, err := ValidateProfile(req, refNow); !errors.Is(err, ErrInvalidInterests) {
		t.Fatalf("expected duplicate interests rejected, got %v", err)
	}
	req.InterestIDs = nil
	req.Bio = strings.Repeat("a", MaxBioRunes+1)
	if _, err := ValidateProfile(req, refNow); err == nil {
		t.Fatal("expected long bio rejected")
	}
}

func TestValidatePreferences(t *testing.T) {
	p, err := ValidatePreferences(UpdatePreferencesRequest{InterestedIn: []string{"woman", "man"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30})
	if err != nil {
		t.Fatal(err)
	}
	if p.InterestedIn[0] != "man" {
		t.Fatalf("expected sorted genders, got %v", p.InterestedIn)
	}
	bad := []UpdatePreferencesRequest{
		{InterestedIn: []string{"woman"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"woman"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"woman"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 0},
		{InterestedIn: []string{"woman"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 501},
		{InterestedIn: []string{"alien"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man", "man"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 10},
	}
	for i, b := range bad {
		if _, err := ValidatePreferences(b); !errors.Is(err, ErrInvalidPreferences) {
			t.Errorf("case %d: expected rejection, got %v", i, err)
		}
	}
}

func TestPairJitterIsBoundedAndStable(t *testing.T) {
	a := PairJitterKm("viewer", "target")
	if a != PairJitterKm("viewer", "target") {
		t.Fatal("jitter must be stable")
	}
	for i := 0; i < 200; i++ {
		j := PairJitterKm("viewer", string(rune('a'+i%26))+strings.Repeat("x", i))
		if j < -0.9 || j > 0.9 {
			t.Fatalf("jitter out of range: %v", j)
		}
	}
}

func TestRoundCoordinatesAndDistance(t *testing.T) {
	lat, lng, err := RoundCoordinates(48.856613, 2.352222)
	if err != nil || lat != 48.86 || lng != 2.35 {
		t.Fatalf("unexpected rounding %v %v %v", lat, lng, err)
	}
	if _, _, err := RoundCoordinates(91, 0); !errors.Is(err, ErrInvalidLocation) {
		t.Fatal("expected invalid latitude")
	}
	cases := map[float64]int{0.2: 2, 1.9: 2, 3.4: 3, 9.6: 10, 12: 10, 13: 15, 87: 85}
	for in, want := range cases {
		if got := ApproximateDistance(in); got != want {
			t.Errorf("ApproximateDistance(%v) = %d, want %d", in, got, want)
		}
	}
}
