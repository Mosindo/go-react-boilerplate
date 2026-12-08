package profiles

import (
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func validReq() UpdateProfileRequest {
	return UpdateProfileRequest{FirstName: "  Léa ", Birthdate: "1995-03-10", Gender: "woman", Bio: "Hello", City: " Lyon "}
}

func TestAge(t *testing.T) {
	b := time.Date(2008, 6, 16, 0, 0, 0, 0, time.UTC)
	if Age(b, now) != 17 {
		t.Fatal("birthday tomorrow: still 17")
	}
	b = time.Date(2008, 6, 15, 0, 0, 0, 0, time.UTC)
	if Age(b, now) != 18 {
		t.Fatal("birthday today: 18")
	}
}

func TestValidateProfileNormalizes(t *testing.T) {
	out, err := ValidateProfile(validReq(), now)
	if err != nil {
		t.Fatal(err)
	}
	if out.FirstName != "Léa" || out.City != "Lyon" || out.Gender != "woman" {
		t.Fatalf("unexpected normalization %+v", out)
	}
}

func TestValidateProfileRejectsMinors(t *testing.T) {
	req := validReq()
	req.Birthdate = "2009-01-01"
	if _, err := ValidateProfile(req, now); err == nil {
		t.Fatal("minors must be rejected")
	}
}

func TestValidateProfileRejectsBadInput(t *testing.T) {
	mutations := map[string]func(*UpdateProfileRequest){
		"empty name":   func(r *UpdateProfileRequest) { r.FirstName = "  " },
		"digits name":  func(r *UpdateProfileRequest) { r.FirstName = "R2D2" },
		"bad date":     func(r *UpdateProfileRequest) { r.Birthdate = "10/03/1995" },
		"old":          func(r *UpdateProfileRequest) { r.Birthdate = "1900-01-01" },
		"gender":       func(r *UpdateProfileRequest) { r.Gender = "other" },
		"height":       func(r *UpdateProfileRequest) { h := 300; r.HeightCm = &h },
		"goal":         func(r *UpdateProfileRequest) { g := "marriage"; r.RelationshipGoal = &g },
		"bio too long": func(r *UpdateProfileRequest) { r.Bio = strings.Repeat("a", 501) },
	}
	for name, mutate := range mutations {
		req := validReq()
		mutate(&req)
		if _, err := ValidateProfile(req, now); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	p, err := ValidatePreferences(UpdatePreferencesRequest{InterestedIn: []string{"man", "man", "woman"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30})
	if err != nil || len(p.InterestedIn) != 2 {
		t.Fatalf("unexpected %+v %v", p, err)
	}
	bad := []UpdatePreferencesRequest{
		{InterestedIn: []string{}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"alien"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 0},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestValidateInterestIDs(t *testing.T) {
	ids, err := ValidateInterestIDs([]int{3, 3, 4})
	if err != nil || len(ids) != 2 {
		t.Fatalf("unexpected %v %v", ids, err)
	}
	if _, err := ValidateInterestIDs(make([]int, 11)); err == nil {
		t.Fatal("expected too many interests")
	}
}

func TestMissingFields(t *testing.T) {
	if m := MissingFields(StoredProfile{}); len(m) != 4 {
		t.Fatalf("expected 4 missing, got %v", m)
	}
	b := now
	g := "man"
	if m := MissingFields(StoredProfile{FirstName: "A", Birthdate: &b, Gender: &g, PhotoCount: 1}); len(m) != 0 {
		t.Fatalf("expected complete, got %v", m)
	}
}
