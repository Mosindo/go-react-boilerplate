package profiles

import (
	"strings"
	"testing"
	"time"
)

func validRequest() UpsertProfileRequest {
	return UpsertProfileRequest{
		FirstName:        "  Camille ",
		Birthdate:        "1995-06-15",
		Gender:           "Woman",
		Bio:              "Hello\x00 there",
		RelationshipGoal: "",
		Interests:        []string{"Hiking", "hiking", " music "},
	}
}

func TestAgeOn(t *testing.T) {
	b := time.Date(2000, 3, 10, 0, 0, 0, 0, time.UTC)
	if got := AgeOn(b, time.Date(2018, 3, 9, 0, 0, 0, 0, time.UTC)); got != 17 {
		t.Fatalf("day before birthday: got %d", got)
	}
	if got := AgeOn(b, time.Date(2018, 3, 10, 0, 0, 0, 0, time.UTC)); got != 18 {
		t.Fatalf("on birthday: got %d", got)
	}
}

func TestValidateProfileNormalises(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	in, err := ValidateProfile(validRequest(), now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if in.FirstName != "Camille" || in.Gender != "woman" || in.RelationshipGoal != "unsure" {
		t.Fatalf("unexpected normalisation: %+v", in)
	}
	if strings.ContainsRune(in.Bio, '\x00') {
		t.Fatal("control characters must be stripped")
	}
	if len(in.Interests) != 2 {
		t.Fatalf("interests must be deduplicated, got %v", in.Interests)
	}
}

func TestValidateProfileRejections(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := map[string]func(r *UpsertProfileRequest){
		"underage":     func(r *UpsertProfileRequest) { r.Birthdate = "2010-01-01" },
		"just_under":   func(r *UpsertProfileRequest) { r.Birthdate = "2008-01-02" },
		"bad_date":     func(r *UpsertProfileRequest) { r.Birthdate = "1995-02-30" },
		"gender":       func(r *UpsertProfileRequest) { r.Gender = "robot" },
		"goal":         func(r *UpsertProfileRequest) { r.RelationshipGoal = "everything" },
		"empty_name":   func(r *UpsertProfileRequest) { r.FirstName = "   " },
		"html_name":    func(r *UpsertProfileRequest) { r.FirstName = "<script>" },
		"long_bio":     func(r *UpsertProfileRequest) { r.Bio = strings.Repeat("a", 501) },
		"interests":    func(r *UpsertProfileRequest) { r.Interests = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} },
		"too_old_date": func(r *UpsertProfileRequest) { r.Birthdate = "1890-01-01" },
	}
	for name, mutate := range cases {
		req := validRequest()
		mutate(&req)
		if _, err := ValidateProfile(req, now); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	req := validRequest()
	req.Birthdate = "2008-01-01"
	if _, err := ValidateProfile(req, now); err != nil {
		t.Errorf("exactly 18 must be accepted: %v", err)
	}
}

func TestCoarsenCoordinates(t *testing.T) {
	lat, lng, err := CoarsenCoordinates(48.856613, 2.352222)
	if err != nil || lat != 48.86 || lng != 2.35 {
		t.Fatalf("got %v %v %v", lat, lng, err)
	}
	if _, _, err := CoarsenCoordinates(91, 0); err == nil {
		t.Fatal("latitude out of range must fail")
	}
}

func TestApproximateDistance(t *testing.T) {
	cases := map[float64]int{0.2: 1, 1.4: 1, 3.6: 4, 12: 10, 13: 15, 99: 100, 143: 140}
	for in, want := range cases {
		if got := ApproximateDistanceKm(in); got != want {
			t.Errorf("ApproximateDistanceKm(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	yes := true
	ok := PreferencesRequest{InterestedIn: []string{"man", "Man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30, Discoverable: &yes, ShowDistance: &yes}
	p, err := ValidatePreferences(ok)
	if err != nil || len(p.InterestedIn) != 1 {
		t.Fatalf("unexpected: %+v %v", p, err)
	}
	bad := []PreferencesRequest{
		{InterestedIn: []string{"alien"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30, Discoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, MinAge: 17, MaxAge: 40, MaxDistanceKm: 30, Discoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, MinAge: 45, MaxAge: 40, MaxDistanceKm: 30, Discoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 900, Discoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}
