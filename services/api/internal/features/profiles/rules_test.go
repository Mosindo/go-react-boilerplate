package profiles

import (
	"errors"
	"testing"
	"time"

	"example.com/api/internal/platform/httpx"
)

var refNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func fieldsOf(t *testing.T, err error) map[string]string {
	t.Helper()
	var vErr *httpx.ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("expected validation error, got %v", err)
	}
	return vErr.Fields
}

func TestAgeAt(t *testing.T) {
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18}, // birthday today
		{"2008-06-16", 17}, // birthday tomorrow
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

func TestBirthdateBoundsMatchAgeAt(t *testing.T) {
	earliest, latest := BirthdateBounds(25, 30, refNow)
	if AgeAt(latest, refNow) != 25 || AgeAt(latest.AddDate(0, 0, 1), refNow) != 24 {
		t.Fatalf("latest bound wrong: %s", latest)
	}
	if AgeAt(earliest, refNow) != 30 || AgeAt(earliest.AddDate(0, 0, -1), refNow) != 31 {
		t.Fatalf("earliest bound wrong: %s", earliest)
	}
}

func TestValidateProfileEnforcesAdultsOnly(t *testing.T) {
	in := ProfileInput{FirstName: "Lou", Birthdate: "2008-06-16", Gender: "woman"}
	if f := fieldsOf(t, mustErr(ValidateProfile(in, refNow))); f["birthdate"] == "" {
		t.Fatalf("expected birthdate error, got %v", f)
	}
	in.Birthdate = "2008-06-15"
	if _, err := ValidateProfile(in, refNow); err != nil {
		t.Fatalf("18 today must be accepted: %v", err)
	}
}

func TestValidateProfileNormalisesAndRejects(t *testing.T) {
	goal := "long_term"
	height := 175
	out, err := ValidateProfile(ProfileInput{
		FirstName:        "  Marie   Anne ",
		Birthdate:        "1995-03-10",
		Gender:           "woman",
		Bio:              "  Hello\x00 there ",
		City:             " Lyon ",
		HeightCm:         &height,
		RelationshipGoal: &goal,
		InterestIDs:      []int{3, 3, 4},
	}, refNow)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if out.FirstName != "Marie Anne" || out.Bio != "Hello there" || out.City != "Lyon" {
		t.Fatalf("unexpected normalisation: %+v", out)
	}
	if len(out.InterestIDs) != 2 {
		t.Fatalf("expected deduplicated interests, got %v", out.InterestIDs)
	}

	bad := 300
	badGoal := "casual"
	f := fieldsOf(t, mustErr(ValidateProfile(ProfileInput{
		FirstName:        "<script>",
		Birthdate:        "not-a-date",
		Gender:           "robot",
		HeightCm:         &bad,
		RelationshipGoal: &badGoal,
		InterestIDs:      []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
	}, refNow)))
	for _, key := range []string{"firstName", "birthdate", "gender", "heightCm", "relationshipGoal", "interestIds"} {
		if f[key] == "" {
			t.Errorf("expected error on %s, got %v", key, f)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	p, err := ValidatePreferences(Preferences{InterestedIn: []string{"woman", "man", "woman"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30})
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if len(p.InterestedIn) != 2 {
		t.Fatalf("expected dedupe, got %v", p.InterestedIn)
	}
	f := fieldsOf(t, mustErr(ValidatePreferences(Preferences{InterestedIn: nil, MinAge: 40, MaxAge: 30, MaxDistanceKm: 0})))
	for _, key := range []string{"interestedIn", "maxAge", "maxDistanceKm"} {
		if f[key] == "" {
			t.Errorf("expected error on %s, got %v", key, f)
		}
	}
	f = fieldsOf(t, mustErr(ValidatePreferences(Preferences{InterestedIn: []string{"alien"}, MinAge: 17, MaxAge: 30, MaxDistanceKm: 10})))
	if f["interestedIn"] == "" || f["minAge"] == "" {
		t.Errorf("unexpected fields %v", f)
	}
}

func TestLocationIsCoarsened(t *testing.T) {
	lat, lon := 48.858372, 2.294481
	gotLat, gotLon, err := ValidateLocation(LocationInput{Latitude: &lat, Longitude: &lon})
	if err != nil {
		t.Fatal(err)
	}
	if gotLat != 48.86 || gotLon != 2.29 {
		t.Fatalf("expected rounding to 2 decimals, got %v,%v", gotLat, gotLon)
	}
	bad := 91.0
	if _, _, err := ValidateLocation(LocationInput{Latitude: &bad, Longitude: &lon}); err == nil {
		t.Fatal("expected invalid latitude")
	}
	if RoundDistance(0.2) != 1 || RoundDistance(12.6) != 13 {
		t.Fatal("unexpected distance rounding")
	}
}

func mustErr[T any](_ T, err error) error {
	return err
}
