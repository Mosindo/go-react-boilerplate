package profiles

import (
	"errors"
	"testing"
	"time"
)

var now = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func validRequest() UpsertRequest {
	return UpsertRequest{
		FirstName:    "  Léa  ",
		BirthDate:    "1995-03-02",
		Gender:       "woman",
		Bio:          "Bonjour\r\n\n\n\nà tous ",
		InterestedIn: []string{"man", "man", "nonbinary"},
		Interests:    []string{"hiking", " hiking ", "coffee"},
	}
}

func TestAge(t *testing.T) {
	if got := Age(time.Date(2008, 6, 16, 0, 0, 0, 0, time.UTC), now); got != 17 {
		t.Fatalf("day before birthday: got %d", got)
	}
	if got := Age(time.Date(2008, 6, 15, 0, 0, 0, 0, time.UTC), now); got != 18 {
		t.Fatalf("birthday: got %d", got)
	}
}

func TestValidateUpsertNormalizes(t *testing.T) {
	in, err := ValidateUpsert(validRequest(), now)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if in.FirstName != "Léa" {
		t.Errorf("first name not trimmed: %q", in.FirstName)
	}
	if in.Bio != "Bonjour\n\nà tous" {
		t.Errorf("bio not normalized: %q", in.Bio)
	}
	if len(in.InterestedIn) != 2 || len(in.Interests) != 2 {
		t.Errorf("duplicates not removed: %v %v", in.InterestedIn, in.Interests)
	}
	if in.AgeMin != 18 || in.AgeMax != 99 || in.MaxDistanceKm != 50 || in.LookingFor != "unsure" {
		t.Errorf("defaults not applied: %+v", in)
	}
}

func TestValidateUpsertRejects(t *testing.T) {
	cases := map[string]struct {
		mutate func(*UpsertRequest)
		want   error
	}{
		"minor":           {func(r *UpsertRequest) { r.BirthDate = "2010-01-01" }, ErrUnderage},
		"future birth":    {func(r *UpsertRequest) { r.BirthDate = "2030-01-01" }, ErrInvalidBirthDate},
		"bad date":        {func(r *UpsertRequest) { r.BirthDate = "15/03/1995" }, ErrInvalidBirthDate},
		"digits in name":  {func(r *UpsertRequest) { r.FirstName = "L3a" }, ErrInvalidFirstName},
		"html in name":    {func(r *UpsertRequest) { r.FirstName = "<b>Léa</b>" }, ErrInvalidFirstName},
		"empty name":      {func(r *UpsertRequest) { r.FirstName = "   " }, ErrInvalidFirstName},
		"gender":          {func(r *UpsertRequest) { r.Gender = "robot" }, ErrInvalidGender},
		"interested none": {func(r *UpsertRequest) { r.InterestedIn = nil }, ErrInvalidPreference},
		"interested bad":  {func(r *UpsertRequest) { r.InterestedIn = []string{"cats"} }, ErrInvalidPreference},
		"age range":       {func(r *UpsertRequest) { r.AgeMin, r.AgeMax = 40, 30 }, ErrInvalidPreference},
		"age below 18":    {func(r *UpsertRequest) { r.AgeMin = 16 }, ErrInvalidPreference},
		"distance":        {func(r *UpsertRequest) { r.MaxDistanceKm = 9000 }, ErrInvalidPreference},
		"looking for":     {func(r *UpsertRequest) { r.LookingFor = "money" }, ErrInvalidLookingFor},
		"too many interests": {func(r *UpsertRequest) {
			r.Interests = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
		}, ErrInvalidInterests},
	}
	for name, tc := range cases {
		req := validRequest()
		tc.mutate(&req)
		if _, err := ValidateUpsert(req, now); !errors.Is(err, tc.want) {
			t.Errorf("%s: expected %v, got %v", name, tc.want, err)
		}
	}
}

func TestCoarsenLocation(t *testing.T) {
	lat, lon, err := CoarsenLocation(48.856613, 2.352222)
	if err != nil {
		t.Fatal(err)
	}
	if lat != 48.86 || lon != 2.35 {
		t.Fatalf("unexpected rounding: %v %v", lat, lon)
	}
	if _, _, err := CoarsenLocation(91, 0); !errors.Is(err, ErrInvalidLocation) {
		t.Fatal("expected out of range latitude to fail")
	}
}

func TestDistance(t *testing.T) {
	// Paris -> Lyon is ~392 km.
	d := DistanceKm(48.8566, 2.3522, 45.7640, 4.8357)
	if d < 385 || d > 400 {
		t.Fatalf("unexpected distance %.1f", d)
	}
	if DisplayDistanceKm(0.2) != 1 {
		t.Fatal("distances under 1 km must display as 1 km")
	}
}
