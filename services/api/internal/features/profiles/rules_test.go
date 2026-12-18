package profiles

import (
	"errors"
	"testing"
	"time"
)

var refNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func TestAgeAt(t *testing.T) {
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18},
		{"2008-06-16", 17},
		{"1990-01-01", 36},
		{"2000-02-29", 26},
	}
	for _, tc := range cases {
		b, _ := time.Parse("2006-01-02", tc.birth)
		if got := AgeAt(b, refNow); got != tc.want {
			t.Errorf("AgeAt(%s) = %d, want %d", tc.birth, got, tc.want)
		}
	}
}

func TestNormalizeProfileEnforcesAdultsOnly(t *testing.T) {
	base := UpsertProfileInput{FirstName: "Camille", Birthdate: "2008-06-16", Gender: "woman"}
	if _, err := normalizeProfile(base, refNow); !errors.Is(err, ErrTooYoung) {
		t.Fatalf("expected ErrTooYoung, got %v", err)
	}
	base.Birthdate = "2008-06-15"
	rec, err := normalizeProfile(base, refNow)
	if err != nil {
		t.Fatalf("18 today must be accepted: %v", err)
	}
	if rec.FirstName != "Camille" || rec.Gender != "woman" {
		t.Fatalf("unexpected record %+v", rec)
	}
	base.Birthdate = "1890-01-01"
	if _, err := normalizeProfile(base, refNow); !errors.Is(err, ErrInvalidAge) {
		t.Fatalf("expected ErrInvalidAge, got %v", err)
	}
	base.Birthdate = "15/06/1990"
	if _, err := normalizeProfile(base, refNow); !errors.Is(err, ErrInvalidBirthdate) {
		t.Fatalf("expected ErrInvalidBirthdate, got %v", err)
	}
}

func TestNormalizeProfileCleansAndValidatesFields(t *testing.T) {
	in := UpsertProfileInput{
		FirstName:   "  Jean-Éloïse   d'Arc ",
		Birthdate:   "1995-03-10",
		Gender:      " NonBinary ",
		Bio:         "Bonjour\x00 !\n\n\n\nÀ bientôt",
		InterestIDs: []int{3, 3, 5},
	}
	rec, err := normalizeProfile(in, refNow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.FirstName != "Jean-Éloïse d'Arc" {
		t.Fatalf("name not normalized: %q", rec.FirstName)
	}
	if rec.Gender != GenderNonBinary {
		t.Fatalf("gender not normalized: %q", rec.Gender)
	}
	if rec.Bio != "Bonjour !\n\nÀ bientôt" {
		t.Fatalf("bio not cleaned: %q", rec.Bio)
	}
	if len(rec.InterestIDs) != 2 {
		t.Fatalf("interest ids should be deduplicated: %v", rec.InterestIDs)
	}

	for _, bad := range []string{"", "   ", "R2D2", "<script>", "----"} {
		in.FirstName = bad
		if _, err := normalizeProfile(in, refNow); !errors.Is(err, ErrInvalidFirstName) {
			t.Errorf("name %q should be rejected, got %v", bad, err)
		}
	}
	in.FirstName = "Alex"
	in.Gender = "robot"
	if _, err := normalizeProfile(in, refNow); !errors.Is(err, ErrInvalidGender) {
		t.Fatalf("expected ErrInvalidGender, got %v", err)
	}
	in.Gender = "man"
	in.InterestIDs = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	if _, err := normalizeProfile(in, refNow); !errors.Is(err, ErrTooManyInterests) {
		t.Fatalf("expected ErrTooManyInterests, got %v", err)
	}
}

func TestNormalizePreferences(t *testing.T) {
	prefs, err := normalizePreferences(PreferencesInput{InterestedIn: []string{"Woman", "woman", "man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(prefs.InterestedIn) != 2 {
		t.Fatalf("expected deduplicated genders, got %v", prefs.InterestedIn)
	}
	bad := []PreferencesInput{
		{InterestedIn: nil, MinAge: 18, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"alien"}, MinAge: 18, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 17, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 40, MaxAge: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, MinAge: 18, MaxAge: 30, MaxDistanceKm: 0},
		{InterestedIn: []string{"man"}, MinAge: 18, MaxAge: 30, MaxDistanceKm: 501},
	}
	for i, in := range bad {
		if _, err := normalizePreferences(in); err == nil {
			t.Errorf("case %d should be rejected", i)
		}
	}
}

func TestLocationPrivacyHelpers(t *testing.T) {
	if got := CoarsenCoordinate(48.856613); got != 48.86 {
		t.Fatalf("coordinate not coarsened: %v", got)
	}
	if got := CoarsenCoordinate(-2.294481); got != -2.29 {
		t.Fatalf("coordinate not coarsened: %v", got)
	}
	cases := map[float64]int{0.2: 1, 1.4: 1, 3.6: 4, 12: 10, 13: 15, 48: 50, 77: 80, 123: 120}
	for in, want := range cases {
		if got := RoundDistance(in); got != want {
			t.Errorf("RoundDistance(%v) = %d, want %d", in, got, want)
		}
	}
	if err := validateCoordinates(91, 0); err == nil {
		t.Fatal("latitude 91 must be rejected")
	}
	if err := validateCoordinates(10, -181); err == nil {
		t.Fatal("longitude -181 must be rejected")
	}
}
