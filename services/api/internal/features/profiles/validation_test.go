package profiles

import (
	"errors"
	"testing"
	"time"

	"example.com/api/internal/platform/httpx"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func validReq() UpdateProfileRequest {
	return UpdateProfileRequest{
		FirstName: "  Léa  ", Birthdate: "1995-03-02", Gender: "woman",
		Bio: "  Hello\nworld  ", Interests: []string{"Hiking", "hiking", "cinema"},
	}
}

func TestAgeOn(t *testing.T) {
	b := time.Date(2008, 6, 16, 0, 0, 0, 0, time.UTC)
	if AgeOn(b, now) != 17 {
		t.Fatal("expected 17 the day before birthday")
	}
	if AgeOn(b, now.AddDate(0, 0, 1)) != 18 {
		t.Fatal("expected 18 on birthday")
	}
}

func TestValidateProfileNormalizes(t *testing.T) {
	in, err := ValidateProfile(validReq(), now)
	if err != nil {
		t.Fatal(err)
	}
	if in.FirstName != "Léa" || in.Bio != "Hello\nworld" || in.RelationshipGoal != "unsure" {
		t.Fatalf("unexpected normalization: %+v", in)
	}
	if len(in.InterestSlugs) != 2 || in.InterestSlugs[0] != "hiking" {
		t.Fatalf("expected deduplicated lowercase interests, got %v", in.InterestSlugs)
	}
}

func TestValidateProfileRejectsMinors(t *testing.T) {
	req := validReq()
	req.Birthdate = "2010-01-01"
	_, err := ValidateProfile(req, now)
	var apiErr *httpx.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "underage" {
		t.Fatalf("expected underage error, got %v", err)
	}
}

func TestValidateProfileRejectsBadInput(t *testing.T) {
	cases := []func(r *UpdateProfileRequest){
		func(r *UpdateProfileRequest) { r.FirstName = "" },
		func(r *UpdateProfileRequest) { r.FirstName = "<script>" },
		func(r *UpdateProfileRequest) { r.Gender = "robot" },
		func(r *UpdateProfileRequest) { r.Birthdate = "02/03/1995" },
		func(r *UpdateProfileRequest) { r.Birthdate = "1900-01-01" },
		func(r *UpdateProfileRequest) { h := 50; r.HeightCm = &h },
		func(r *UpdateProfileRequest) { r.RelationshipGoal = "marriage-now" },
		func(r *UpdateProfileRequest) {
			r.Interests = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
		},
	}
	for i, mutate := range cases {
		req := validReq()
		mutate(&req)
		if _, err := ValidateProfile(req, now); err == nil {
			t.Errorf("case %d: expected validation error", i)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	p, err := ValidatePreferences(UpdatePreferencesRequest{InterestedIn: []string{"woman", "man", "woman"}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.InterestedIn) != 2 || p.InterestedIn[0] != "man" {
		t.Fatalf("expected sorted dedup genders, got %v", p.InterestedIn)
	}
	bad := []UpdatePreferencesRequest{
		{InterestedIn: []string{"alien"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 18, AgeMax: 30, MaxDistanceKm: 501},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestCoarsenCoordinates(t *testing.T) {
	lat, lng, err := CoarsenCoordinates(48.856614, 2.3522219)
	if err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lng != 2.35 {
		t.Fatalf("expected snapped coordinates, got %v %v", lat, lng)
	}
	if _, _, err := CoarsenCoordinates(91, 0); err == nil {
		t.Fatal("expected out-of-range error")
	}
}

func TestApproximateDistance(t *testing.T) {
	cases := map[float64]int{0.2: 1, 1.4: 1, 3.6: 4, 12: 10, 13: 15, 87.4: 85}
	for in, want := range cases {
		if got := ApproximateDistanceKm(in); got != want {
			t.Errorf("%v km: want %d got %d", in, want, got)
		}
	}
}
