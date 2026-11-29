package profiles

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var refNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func baseRequest() UpsertProfileRequest {
	return UpsertProfileRequest{FirstName: "  Camille  ", Birthdate: "1995-03-20", Gender: "woman", Bio: "Hello\n\n\n\nworld  !"}
}

func TestAgeOn(t *testing.T) {
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18},
		{"2008-06-16", 17},
		{"1995-03-20", 31},
	}
	for _, c := range cases {
		b, _ := time.Parse("2006-01-02", c.birth)
		if got := AgeOn(b, refNow); got != c.want {
			t.Errorf("AgeOn(%s) = %d, want %d", c.birth, got, c.want)
		}
	}
}

func TestNormalizeProfileCleansInput(t *testing.T) {
	in, err := NormalizeProfile(baseRequest(), refNow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if in.FirstName != "Camille" {
		t.Fatalf("name not trimmed: %q", in.FirstName)
	}
	if in.Bio != "Hello\n\nworld !" {
		t.Fatalf("bio not normalised: %q", in.Bio)
	}
	if in.InterestIDs == nil {
		t.Fatal("interest ids must default to an empty slice")
	}
}

func TestNormalizeProfileRejectsMinorsAndBadInput(t *testing.T) {
	cases := map[string]func(*UpsertProfileRequest){
		"minor":          func(r *UpsertProfileRequest) { r.Birthdate = "2008-06-16" },
		"bad date":       func(r *UpsertProfileRequest) { r.Birthdate = "2000-02-30" },
		"name digits":    func(r *UpsertProfileRequest) { r.FirstName = "R2D2" },
		"name html":      func(r *UpsertProfileRequest) { r.FirstName = "<b>x</b>" },
		"long bio":       func(r *UpsertProfileRequest) { r.Bio = strings.Repeat("a", 501) },
		"bad goal":       func(r *UpsertProfileRequest) { g := "marriage"; r.RelationshipGoal = &g },
		"dup interests":  func(r *UpsertProfileRequest) { r.InterestIDs = []int{1, 1} },
		"many interests": func(r *UpsertProfileRequest) { r.InterestIDs = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} },
	}
	for name, mutate := range cases {
		req := baseRequest()
		mutate(&req)
		_, err := NormalizeProfile(req, refNow)
		var vErr *ValidationError
		if !errors.As(err, &vErr) {
			t.Errorf("%s: expected validation error, got %v", name, err)
		}
	}
}

func TestNormalizePreferences(t *testing.T) {
	if _, err := NormalizePreferences(PreferencesRequest{InterestedIn: []string{"man"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30}); err != nil {
		t.Fatalf("valid prefs rejected: %v", err)
	}
	bad := []PreferencesRequest{
		{InterestedIn: []string{}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"robot"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 900},
	}
	for i, req := range bad {
		if _, err := NormalizePreferences(req); err == nil {
			t.Errorf("case %d should be rejected", i)
		}
	}
}

func TestLocationPrivacyHelpers(t *testing.T) {
	if got := RoundCoordinate(48.856613); got != 48.86 {
		t.Fatalf("RoundCoordinate = %v", got)
	}
	if got := RoundCoordinate(-0.004); got != 0 {
		t.Fatalf("RoundCoordinate small negative = %v", got)
	}
	if ApproxDistanceKm(0.2) != 1 || ApproxDistanceKm(1.01) != 2 || ApproxDistanceKm(12.3) != 13 {
		t.Fatal("ApproxDistanceKm rounding is wrong")
	}
}
