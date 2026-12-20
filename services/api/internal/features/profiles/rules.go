package profiles

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/api/internal/platform/httpx"
)

var firstNamePattern = regexp.MustCompile(`^[\p{L}][\p{L}\p{M} '\-]*$`)

// AgeAt returns the age in full years at the given instant.
func AgeAt(birthdate, now time.Time) int {
	now = now.UTC()
	age := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		age--
	}
	return age
}

// BirthdateBounds returns the (inclusive) birthdate range for people aged
// minAge..maxAge on `now`.
func BirthdateBounds(minAge, maxAge int, now time.Time) (earliest, latest time.Time) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	latest = today.AddDate(-minAge, 0, 0)
	earliest = today.AddDate(-(maxAge + 1), 0, 1)
	return earliest, latest
}

// RoundCoordinate keeps two decimals (~1.1 km at the equator) so the exact
// position of a user is never stored.
func RoundCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

// RoundDistance converts an exact distance into the coarse value shown to
// other users (whole kilometres, never below 1).
func RoundDistance(km float64) int {
	if km < 1 {
		return 1
	}
	return int(math.Round(km))
}

func cleanText(s string) string {
	s = strings.TrimSpace(s)
	return strings.Map(func(r rune) rune {
		// Drop control characters except newlines in free text.
		if r < 0x20 && r != '\n' {
			return -1
		}
		if r == 0x7f {
			return -1
		}
		return r
	}, s)
}

// ValidateProfile checks and normalises a profile input.
func ValidateProfile(in ProfileInput, now time.Time) (ValidProfile, error) {
	fields := map[string]string{}
	out := ValidProfile{
		FirstName:   strings.Join(strings.Fields(cleanText(in.FirstName)), " "),
		Gender:      strings.TrimSpace(in.Gender),
		Bio:         cleanText(in.Bio),
		City:        strings.Join(strings.Fields(cleanText(in.City)), " "),
		JobTitle:    strings.Join(strings.Fields(cleanText(in.JobTitle)), " "),
		HeightCm:    in.HeightCm,
		InterestIDs: nil,
	}

	if n := utf8.RuneCountInString(out.FirstName); n == 0 {
		fields["firstName"] = "required"
	} else if n > 40 || !firstNamePattern.MatchString(out.FirstName) {
		fields["firstName"] = "invalid"
	}

	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(in.Birthdate))
	if err != nil {
		fields["birthdate"] = "invalid"
	} else {
		age := AgeAt(birthdate, now)
		switch {
		case birthdate.After(now):
			fields["birthdate"] = "invalid"
		case age < MinAge:
			fields["birthdate"] = "you must be at least 18"
		case age > MaxAge:
			fields["birthdate"] = "invalid"
		}
		out.Birthdate = birthdate
	}

	if !slices.Contains(Genders, out.Gender) {
		fields["gender"] = "invalid"
	}
	if utf8.RuneCountInString(out.Bio) > 500 {
		fields["bio"] = "must be at most 500 characters"
	}
	if utf8.RuneCountInString(out.City) > 80 {
		fields["city"] = "must be at most 80 characters"
	}
	if utf8.RuneCountInString(out.JobTitle) > 80 {
		fields["jobTitle"] = "must be at most 80 characters"
	}
	if in.HeightCm != nil && (*in.HeightCm < 120 || *in.HeightCm > 230) {
		fields["heightCm"] = "must be between 120 and 230"
	}
	if in.RelationshipGoal != nil {
		goal := strings.TrimSpace(*in.RelationshipGoal)
		if goal == "" {
			out.RelationshipGoal = nil
		} else if !slices.Contains(RelationshipGoals, goal) {
			fields["relationshipGoal"] = "invalid"
		} else {
			out.RelationshipGoal = &goal
		}
	}

	seen := map[int]bool{}
	for _, id := range in.InterestIDs {
		if id <= 0 {
			fields["interestIds"] = "invalid"
			break
		}
		if !seen[id] {
			seen[id] = true
			out.InterestIDs = append(out.InterestIDs, id)
		}
	}
	if len(out.InterestIDs) > MaxInterests {
		fields["interestIds"] = "at most 10 interests"
	}

	if len(fields) > 0 {
		return ValidProfile{}, &httpx.ValidationError{Fields: fields}
	}
	return out, nil
}

// ValidatePreferences checks and normalises discovery preferences.
func ValidatePreferences(in Preferences) (Preferences, error) {
	fields := map[string]string{}
	var genders []string
	for _, g := range in.InterestedIn {
		g = strings.TrimSpace(g)
		if !slices.Contains(Genders, g) {
			fields["interestedIn"] = "invalid"
			break
		}
		if !slices.Contains(genders, g) {
			genders = append(genders, g)
		}
	}
	if len(genders) == 0 && fields["interestedIn"] == "" {
		fields["interestedIn"] = "choose at least one"
	}
	if in.MinAge < MinAge || in.MinAge > MaxAge {
		fields["minAge"] = "must be between 18 and 99"
	}
	if in.MaxAge < MinAge || in.MaxAge > MaxAge {
		fields["maxAge"] = "must be between 18 and 99"
	} else if in.MaxAge < in.MinAge {
		fields["maxAge"] = "must be greater than or equal to minAge"
	}
	if in.MaxDistanceKm < 1 || in.MaxDistanceKm > MaxDistanceKm {
		fields["maxDistanceKm"] = "must be between 1 and 500"
	}
	if len(fields) > 0 {
		return Preferences{}, &httpx.ValidationError{Fields: fields}
	}
	slices.Sort(genders)
	return Preferences{InterestedIn: genders, MinAge: in.MinAge, MaxAge: in.MaxAge, MaxDistanceKm: in.MaxDistanceKm}, nil
}

// ValidateLocation checks coordinates and rounds them.
func ValidateLocation(in LocationInput) (float64, float64, error) {
	fields := map[string]string{}
	if in.Latitude == nil || math.IsNaN(*in.Latitude) || *in.Latitude < -90 || *in.Latitude > 90 {
		fields["latitude"] = "invalid"
	}
	if in.Longitude == nil || math.IsNaN(*in.Longitude) || *in.Longitude < -180 || *in.Longitude > 180 {
		fields["longitude"] = "invalid"
	}
	if len(fields) > 0 {
		return 0, 0, &httpx.ValidationError{Fields: fields}
	}
	return RoundCoordinate(*in.Latitude), RoundCoordinate(*in.Longitude), nil
}
