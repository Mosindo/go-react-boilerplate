package profiles

import (
	"errors"
	"testing"
	"time"
)

var refNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func TestAgeAt(t *testing.T) {
	cases := []struct {
		birth string
		want  int
	}{
		{"2008-06-15", 18}, // birthday today
		{"2008-06-16", 17}, // birthday tomorrow
		{"1990-01-01", 36},
		{"2000-02-29", 26},
	}
	for _, c := range cases {
		b, _ := time.Parse("2006-01-02", c.birth)
		if got := AgeAt(b, refNow); got != c.want {
			t.Errorf("AgeAt(%s) = %d, want %d", c.birth, got, c.want)
		}
	}
}

func validInput() ProfileInput {
	return ProfileInput{FirstName: "  Léa  Marie ", Birthdate: "1995-04-02", Gender: "woman", Bio: " Hello ", InterestIDs: []int{3, 1, 3}}
}

func TestValidateProfileInput(t *testing.T) {
	out, birth, err := ValidateProfileInput(validInput(), refNow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.FirstName != "Léa Marie" || out.Bio != "Hello" || out.RelationshipGoal != "unsure" {
		t.Fatalf("unexpected normalization: %+v", out)
	}
	if len(out.InterestIDs) != 2 {
		t.Fatalf("expected duplicates removed, got %v", out.InterestIDs)
	}
	if birth.Year() != 1995 {
		t.Fatalf("unexpected birthdate %v", birth)
	}

	mutations := map[string]struct {
		mut  func(*ProfileInput)
		want error
	}{
		"empty name":     {func(p *ProfileInput) { p.FirstName = "  " }, ErrInvalidFirstName},
		"digits in name": {func(p *ProfileInput) { p.FirstName = "L3a" }, ErrInvalidFirstName},
		"html in name":   {func(p *ProfileInput) { p.FirstName = "<b>x</b>" }, ErrInvalidFirstName},
		"bad date":       {func(p *ProfileInput) { p.Birthdate = "02/04/1995" }, ErrInvalidBirthdate},
		"minor":          {func(p *ProfileInput) { p.Birthdate = "2010-01-01" }, ErrTooYoung},
		"future":         {func(p *ProfileInput) { p.Birthdate = "2030-01-01" }, ErrTooYoung},
		"ancient":        {func(p *ProfileInput) { p.Birthdate = "1800-01-01" }, ErrInvalidBirthdate},
		"gender":         {func(p *ProfileInput) { p.Gender = "robot" }, ErrInvalidGender},
		"goal":           {func(p *ProfileInput) { p.RelationshipGoal = "marriage-now" }, ErrInvalidGoal},
		"long bio":       {func(p *ProfileInput) { p.Bio = string(make([]rune, 501)) }, ErrBioTooLong},
		"interest id":    {func(p *ProfileInput) { p.InterestIDs = []int{-1} }, ErrUnknownInterest},
		"too many":       {func(p *ProfileInput) { p.InterestIDs = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} }, ErrTooManyInterests},
	}
	for name, m := range mutations {
		in := validInput()
		m.mut(&in)
		if _, _, err := ValidateProfileInput(in, refNow); !errors.Is(err, m.want) {
			t.Errorf("%s: got %v, want %v", name, err, m.want)
		}
	}
}

func TestValidatePreferences(t *testing.T) {
	ok := Preferences{InterestedIn: []string{"man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30}
	if err := ValidatePreferences(ok); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	bad := []Preferences{
		{InterestedIn: nil, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30},
		{InterestedIn: []string{"cat"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 30},
		{InterestedIn: []string{"man"}, MinAge: 17, MaxAge: 40, MaxDistanceKm: 30},
		{InterestedIn: []string{"man"}, MinAge: 41, MaxAge: 40, MaxDistanceKm: 30},
		{InterestedIn: []string{"man"}, MinAge: 25, MaxAge: 100, MaxDistanceKm: 30},
		{InterestedIn: []string{"man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 0},
		{InterestedIn: []string{"man"}, MinAge: 25, MaxAge: 40, MaxDistanceKm: 501},
	}
	for i, p := range bad {
		if err := ValidatePreferences(p); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
	if got := NormalizeGenders([]string{" woman", "man", "woman", ""}); len(got) != 2 || got[0] != "man" {
		t.Fatalf("unexpected normalization %v", got)
	}
}

func TestLocationPrivacyHelpers(t *testing.T) {
	if CoarsenCoordinate(48.856613) != 48.86 || CoarsenCoordinate(-2.352222) != -2.35 {
		t.Fatal("coordinates must be rounded to 2 decimals")
	}
	cases := map[float64]int{0.2: 1, 1: 1, 3.4: 3, 9.6: 10, 12: 10, 13: 15, 47: 45}
	for in, want := range cases {
		if got := ApproximateDistance(in); got != want {
			t.Errorf("ApproximateDistance(%v) = %d, want %d", in, got, want)
		}
	}
}
