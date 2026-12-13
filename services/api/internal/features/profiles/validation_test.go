package profiles

import (
	"strings"
	"testing"
	"time"

	"example.com/api/internal/platform/apperr"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func TestAge(t *testing.T) {
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18},
		{"2008-06-16", 17},
		{"1990-01-01", 36},
		{"1990-12-31", 35},
	}
	for _, c := range cases {
		b, _ := time.Parse("2006-01-02", c.birth)
		if got := Age(b, now); got != c.want {
			t.Errorf("Age(%s) = %d, want %d", c.birth, got, c.want)
		}
	}
}

func validReq() UpsertProfileRequest {
	return UpsertProfileRequest{FirstName: "  Anne-Marie  ", Birthdate: "1995-04-02", Gender: "woman", Bio: " Hello\n\n\n\nworld ", City: "Lyon"}
}

func TestValidateProfileNormalizes(t *testing.T) {
	fields, err := ValidateProfile(validReq(), now)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if fields.FirstName != "Anne-Marie" || fields.Bio != "Hello\n\nworld" || fields.RelationshipGoal != "unsure" {
		t.Fatalf("unexpected normalization: %+v", fields)
	}
}

func TestValidateProfileRejects(t *testing.T) {
	cases := map[string]func(*UpsertProfileRequest){
		"underage":                  func(r *UpsertProfileRequest) { r.Birthdate = "2008-06-16" },
		"invalid_birthdate":         func(r *UpsertProfileRequest) { r.Birthdate = "15/04/1990" },
		"invalid_gender":            func(r *UpsertProfileRequest) { r.Gender = "robot" },
		"invalid_first_name":        func(r *UpsertProfileRequest) { r.FirstName = "<script>" },
		"bio_too_long":              func(r *UpsertProfileRequest) { r.Bio = strings.Repeat("a", 501) },
		"invalid_relationship_goal": func(r *UpsertProfileRequest) { r.RelationshipGoal = "everything" },
		"invalid_city":              func(r *UpsertProfileRequest) { r.City = "Paris\x00" },
	}
	for code, mutate := range cases {
		req := validReq()
		mutate(&req)
		_, err := ValidateProfile(req, now)
		if !apperr.Is(err, code) {
			t.Errorf("%s: got %v", code, err)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	p, err := ValidatePreferences(PreferencesRequest{InterestedIn: []string{"woman", "woman", "man"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30})
	if err != nil || len(p.InterestedIn) != 2 {
		t.Fatalf("unexpected %+v %v", p, err)
	}
	bad := []PreferencesRequest{
		{InterestedIn: []string{}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"alien"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 0},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 501},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestValidateInterestSlugs(t *testing.T) {
	got, err := ValidateInterestSlugs([]string{"Travel", "travel", " music "})
	if err != nil || len(got) != 2 || got[0] != "travel" {
		t.Fatalf("unexpected %v %v", got, err)
	}
	many := []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8", "a9", "a10", "a11"}
	if _, err := ValidateInterestSlugs(many); !apperr.Is(err, "too_many_interests") {
		t.Fatalf("expected too_many_interests, got %v", err)
	}
}

func TestDefaultPreferences(t *testing.T) {
	p := DefaultPreferences(20)
	if p.AgeMin != 18 || p.AgeMax != 30 || len(p.InterestedIn) != 3 {
		t.Fatalf("unexpected defaults %+v", p)
	}
}
