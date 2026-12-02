package profiles

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func TestAgeOn(t *testing.T) {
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
		if got := AgeOn(b, today); got != c.want {
			t.Errorf("AgeOn(%s) = %d, want %d", c.birth, got, c.want)
		}
	}
}

func validProfile() UpdateProfileRequest {
	return UpdateProfileRequest{FirstName: "  Léa   Marie ", Birthdate: "1995-03-10", Gender: "woman", Bio: " Hello\r\n\n\n\n\nworld\x07 ", City: " Lyon ", InterestIDs: []int{1, 2, 2}}
}

func TestValidateProfileNormalizes(t *testing.T) {
	in, err := ValidateProfile(validProfile(), today)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if in.FirstName != "Léa Marie" || in.City != "Lyon" {
		t.Fatalf("unexpected normalization: %+v", in)
	}
	if in.Bio != "Hello\n\nworld" {
		t.Fatalf("unexpected bio %q", in.Bio)
	}
	if len(in.InterestIDs) != 2 {
		t.Fatalf("expected duplicate interests to be removed: %v", in.InterestIDs)
	}
}

func TestValidateProfileRejections(t *testing.T) {
	mutate := func(f func(*UpdateProfileRequest)) UpdateProfileRequest {
		r := validProfile()
		f(&r)
		return r
	}
	cases := map[string]struct {
		req  UpdateProfileRequest
		want error
	}{
		"empty name":     {mutate(func(r *UpdateProfileRequest) { r.FirstName = "  " }), ErrInvalidName},
		"digits in name": {mutate(func(r *UpdateProfileRequest) { r.FirstName = "L3a" }), ErrInvalidName},
		"long name":      {mutate(func(r *UpdateProfileRequest) { r.FirstName = strings.Repeat("a", 41) }), ErrInvalidName},
		"bad date":       {mutate(func(r *UpdateProfileRequest) { r.Birthdate = "10/03/1995" }), ErrInvalidBirthdate},
		"minor":          {mutate(func(r *UpdateProfileRequest) { r.Birthdate = "2008-06-16" }), ErrUnderage},
		"absurd age":     {mutate(func(r *UpdateProfileRequest) { r.Birthdate = "1800-01-01" }), ErrInvalidBirthdate},
		"gender":         {mutate(func(r *UpdateProfileRequest) { r.Gender = "robot" }), ErrInvalidGender},
		"bio":            {mutate(func(r *UpdateProfileRequest) { r.Bio = strings.Repeat("é", 501) }), ErrBioTooLong},
		"interests":      {mutate(func(r *UpdateProfileRequest) { r.InterestIDs = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} }), ErrTooManyInterests},
		"interest id":    {mutate(func(r *UpdateProfileRequest) { r.InterestIDs = []int{-1} }), ErrUnknownInterest},
	}
	for name, c := range cases {
		if _, err := ValidateProfile(c.req, today); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	p, err := ValidatePreferences(UpdatePreferencesRequest{InterestedIn: []string{"woman", "man", "woman"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.InterestedIn) != 2 || p.InterestedIn[0] != "man" {
		t.Fatalf("expected deduplicated sorted genders, got %v", p.InterestedIn)
	}
	bad := []UpdatePreferencesRequest{
		{InterestedIn: nil, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"alien"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 100, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 0},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 501},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d should be rejected", i)
		}
	}
}

func TestRoundCoordinatesAndDistance(t *testing.T) {
	lat, lng, err := RoundCoordinates(48.856613, 2.352222)
	if err != nil || lat != 48.86 || lng != 2.35 {
		t.Fatalf("unexpected rounding %v %v %v", lat, lng, err)
	}
	for _, c := range [][2]float64{{91, 0}, {0, 181}, {-91, 0}} {
		if _, _, err := RoundCoordinates(c[0], c[1]); !errors.Is(err, ErrInvalidLocation) {
			t.Errorf("expected invalid location for %v", c)
		}
	}
	if DisplayDistance(0.2) != 5 || DisplayDistance(5) != 5 || DisplayDistance(12.4) != 15 || DisplayDistance(50) != 50 || DisplayDistance(51) != 60 {
		t.Fatalf("unexpected display distance rounding")
	}
}
