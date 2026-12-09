package profiles

import (
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func validRequest() UpdateProfileRequest {
	return UpdateProfileRequest{
		FirstName: "  Anne-Laure ",
		Birthdate: "1995-06-16",
		Gender:    "woman",
		Bio:       "Hello\n\n\n\nworld\x00",
		JobTitle:  "  Architecte   d'intérieur ",
		City:      "Lyon",
		Interests: []string{"Travel", "travel", "music"},
	}
}

func TestAgeOn(t *testing.T) {
	b := time.Date(2000, 6, 16, 0, 0, 0, 0, time.UTC)
	if got := AgeOn(b, now); got != 25 {
		t.Fatalf("day before birthday: got %d", got)
	}
	if got := AgeOn(b, now.AddDate(0, 0, 1)); got != 26 {
		t.Fatalf("birthday: got %d", got)
	}
}

func TestValidateProfileNormalises(t *testing.T) {
	in, err := ValidateProfile(validRequest(), now)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if in.FirstName != "Anne-Laure" || in.JobTitle != "Architecte d'intérieur" {
		t.Fatalf("unexpected normalisation: %+v", in)
	}
	if in.Bio != "Hello\n\nworld" {
		t.Fatalf("bio should keep at most two newlines and drop control chars: %q", in.Bio)
	}
	if len(in.Interests) != 2 || in.Interests[0] != "travel" {
		t.Fatalf("interests should be lowercased and deduplicated: %v", in.Interests)
	}
}

func TestValidateProfileRejectsMinors(t *testing.T) {
	req := validRequest()
	req.Birthdate = "2008-06-16" // turns 18 tomorrow
	if _, err := ValidateProfile(req, now); err != ErrUnderage {
		t.Fatalf("expected ErrUnderage, got %v", err)
	}
	req.Birthdate = "2008-06-15" // 18 today
	if _, err := ValidateProfile(req, now); err != nil {
		t.Fatalf("18 year old should be accepted: %v", err)
	}
}

func TestValidateProfileRejectsBadInput(t *testing.T) {
	cases := map[string]func(*UpdateProfileRequest){
		"empty name":      func(r *UpdateProfileRequest) { r.FirstName = "  " },
		"digits in name":  func(r *UpdateProfileRequest) { r.FirstName = "R2D2" },
		"html in name":    func(r *UpdateProfileRequest) { r.FirstName = "<script>" },
		"long name":       func(r *UpdateProfileRequest) { r.FirstName = strings.Repeat("a", 41) },
		"bad date":        func(r *UpdateProfileRequest) { r.Birthdate = "16/06/1995" },
		"absurd age":      func(r *UpdateProfileRequest) { r.Birthdate = "1850-01-01" },
		"unknown gender":  func(r *UpdateProfileRequest) { r.Gender = "robot" },
		"long bio":        func(r *UpdateProfileRequest) { r.Bio = strings.Repeat("é", 501) },
		"too many topics": func(r *UpdateProfileRequest) { r.Interests = strings.Split("a,b,c,d,e,f,g,h,i,j,k", ",") },
	}
	for name, mutate := range cases {
		req := validRequest()
		mutate(&req)
		if _, err := ValidateProfile(req, now); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	yes, no := true, false
	ok := UpdatePreferencesRequest{InterestedIn: []string{"man", "man", "nonbinary"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30, IsDiscoverable: &yes, ShowDistance: &no}
	p, err := ValidatePreferences(ok)
	if err != nil || len(p.InterestedIn) != 2 || p.ShowDistance {
		t.Fatalf("unexpected result %+v %v", p, err)
	}
	bad := []UpdatePreferencesRequest{
		{InterestedIn: nil, AgeMin: 18, AgeMax: 99, MaxDistanceKm: 10, IsDiscoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"cat"}, AgeMin: 18, AgeMax: 99, MaxDistanceKm: 10, IsDiscoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 99, MaxDistanceKm: 10, IsDiscoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10, IsDiscoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 99, MaxDistanceKm: 0, IsDiscoverable: &yes, ShowDistance: &yes},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 99, MaxDistanceKm: 10, IsDiscoverable: nil, ShowDistance: &yes},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}
