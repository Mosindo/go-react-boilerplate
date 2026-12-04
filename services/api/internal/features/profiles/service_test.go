package profiles

import (
	"errors"
	"testing"
	"time"
)

func validRequest() UpsertProfileRequest {
	return UpsertProfileRequest{FirstName: "  Marie   Anne ", Birthdate: "1995-06-15", Gender: "woman", Bio: " Hello ", InterestIDs: []int{3, 1, 3}}
}

func TestAgeAt(t *testing.T) {
	birth := time.Date(2000, 6, 15, 0, 0, 0, 0, time.UTC)
	cases := map[time.Time]int{
		time.Date(2018, 6, 14, 0, 0, 0, 0, time.UTC): 17,
		time.Date(2018, 6, 15, 0, 0, 0, 0, time.UTC): 18,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC):  25,
	}
	for at, want := range cases {
		if got := AgeAt(birth, at); got != want {
			t.Errorf("AgeAt(%s) = %d, want %d", at.Format("2006-01-02"), got, want)
		}
	}
}

func TestValidateProfileNormalises(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	in, err := ValidateProfile(validRequest(), now)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if in.FirstName != "Marie Anne" || in.Bio != "Hello" || len(in.InterestIDs) != 2 {
		t.Fatalf("unexpected normalisation %+v", in)
	}
}

func TestValidateProfileRejections(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := map[string]func(*UpsertProfileRequest){
		"invalid_first_name": func(r *UpsertProfileRequest) { r.FirstName = "R2D2" },
		"underage":           func(r *UpsertProfileRequest) { r.Birthdate = "2008-01-02" },
		"invalid_birthdate":  func(r *UpsertProfileRequest) { r.Birthdate = "1900-01-01" },
		"invalid_gender":     func(r *UpsertProfileRequest) { r.Gender = "other" },
		"invalid_interests":  func(r *UpsertProfileRequest) { r.InterestIDs = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} },
	}
	for code, mutate := range cases {
		req := validRequest()
		mutate(&req)
		_, err := ValidateProfile(req, now)
		var verr *ValidationError
		if !errors.As(err, &verr) || verr.Code != code {
			t.Errorf("%s: got %v", code, err)
		}
	}
	// Exactly 18 today is allowed.
	req := validRequest()
	req.Birthdate = "2008-01-01"
	if _, err := ValidateProfile(req, now); err != nil {
		t.Fatalf("18th birthday should be accepted: %v", err)
	}
}

func TestValidatePreferences(t *testing.T) {
	ok, err := ValidatePreferences(PreferencesRequest{InterestedIn: []string{"man", "man", "woman"}, AgeMin: 25, AgeMax: 35, MaxDistanceKm: 20})
	if err != nil || len(ok.InterestedIn) != 2 {
		t.Fatalf("unexpected %+v %v", ok, err)
	}
	bad := []PreferencesRequest{
		{InterestedIn: []string{"x"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 17, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 40, AgeMax: 30, MaxDistanceKm: 10},
		{InterestedIn: []string{"man"}, AgeMin: 20, AgeMax: 30, MaxDistanceKm: 0},
	}
	for i, req := range bad {
		if _, err := ValidatePreferences(req); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}
