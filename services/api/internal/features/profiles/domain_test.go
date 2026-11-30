package profiles

import (
	"testing"
	"time"
)

func date(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func TestAge(t *testing.T) {
	now := date("2026-06-15")
	cases := map[string]int{"2008-06-15": 18, "2008-06-16": 17, "1990-01-01": 36, "2000-02-29": 26}
	for birth, want := range cases {
		if got := Age(date(birth), now); got != want {
			t.Errorf("Age(%s) = %d, want %d", birth, got, want)
		}
	}
}

func TestBirthdateBoundsMatchesAge(t *testing.T) {
	now := date("2026-06-15")
	oldest, youngest := BirthdateBounds(25, 30, now)
	if Age(youngest, now) != 25 || Age(youngest.AddDate(0, 0, 1), now) != 24 {
		t.Fatalf("youngest bound wrong: %s", youngest)
	}
	if Age(oldest, now) != 30 || Age(oldest.AddDate(0, 0, -1), now) != 31 {
		t.Fatalf("oldest bound wrong: %s", oldest)
	}
}

func validRequest() UpsertProfileRequest {
	return UpsertProfileRequest{
		FirstName:   "  Léa ",
		Birthdate:   "1995-04-12",
		Gender:      GenderWoman,
		Bio:         "Hello\nworld",
		InterestIDs: []int{1, 2, 2},
		Preferences: Preferences{InterestedIn: []string{GenderMan, GenderMan}, AgeMin: 25, AgeMax: 40, MaxDistanceKm: 30},
	}
}

func TestValidateUpsert(t *testing.T) {
	now := date("2026-06-15")
	v, err := ValidateUpsert(validRequest(), now)
	if err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	if v.FirstName != "Léa" || len(v.InterestIDs) != 2 || len(v.Preferences.InterestedIn) != 1 {
		t.Fatalf("normalisation failed: %+v", v)
	}
	if !v.Settings.Discoverable || !v.Settings.ShowDistance {
		t.Fatal("default settings should be on")
	}

	mutations := map[string]func(*UpsertProfileRequest){
		"underage":      func(r *UpsertProfileRequest) { r.Birthdate = "2010-01-01" },
		"future":        func(r *UpsertProfileRequest) { r.Birthdate = "2030-01-01" },
		"bad date":      func(r *UpsertProfileRequest) { r.Birthdate = "12/04/1995" },
		"bad gender":    func(r *UpsertProfileRequest) { r.Gender = "robot" },
		"empty name":    func(r *UpsertProfileRequest) { r.FirstName = "  " },
		"html name":     func(r *UpsertProfileRequest) { r.FirstName = "<script>" },
		"control chars": func(r *UpsertProfileRequest) { r.JobTitle = "a\x00b" },
		"no interest":   func(r *UpsertProfileRequest) { r.Preferences.InterestedIn = nil },
		"age range":     func(r *UpsertProfileRequest) { r.Preferences.AgeMin = 40; r.Preferences.AgeMax = 30 },
		"minor range":   func(r *UpsertProfileRequest) { r.Preferences.AgeMin = 16 },
		"distance":      func(r *UpsertProfileRequest) { r.Preferences.MaxDistanceKm = 0 },
		"interests":     func(r *UpsertProfileRequest) { r.InterestIDs = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} },
	}
	for name, mutate := range mutations {
		req := validRequest()
		mutate(&req)
		if _, err := ValidateUpsert(req, now); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestLocationPrivacyHelpers(t *testing.T) {
	if RoundCoordinate(48.856613) != 48.86 || RoundCoordinate(2.352222) != 2.35 {
		t.Fatal("coordinates must be rounded to 2 decimals")
	}
	cases := map[float64]int{0.2: 1, 3.4: 3, 12.4: 10, 13: 15, 87.6: 90}
	for in, want := range cases {
		if got := ApproxDistance(in); got != want {
			t.Errorf("ApproxDistance(%v) = %d, want %d", in, got, want)
		}
	}
	if ValidateLocation(91, 0) == nil || ValidateLocation(0, 181) == nil || ValidateLocation(48.8, 2.3) != nil {
		t.Fatal("location validation is wrong")
	}
}
