package profiles

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/httpx"
)

const (
	MinAge           = 18
	MaxAge           = 99
	MaxInterests     = 10
	MaxBioRunes      = 500
	MaxFirstNameRune = 40
	MaxJobTitleRunes = 60
	MaxCityRunes     = 80
	MinHeightCm      = 120
	MaxHeightCm      = 230
	MinDistanceKm    = 1
	MaxDistanceKm    = 500
)

// AgeOn returns the age in full years at the given date.
func AgeOn(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// ParseBirthdate validates a YYYY-MM-DD birthdate and the 18+ access rule.
func ParseBirthdate(raw string, now time.Time) (time.Time, error) {
	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, httpx.BadRequest("invalid_birthdate", "birthdate must use the YYYY-MM-DD format")
	}
	age := AgeOn(birthdate, now)
	if age < MinAge {
		return time.Time{}, httpx.BadRequest("underage", "you must be at least 18 years old")
	}
	if age > MaxAge {
		return time.Time{}, httpx.BadRequest("invalid_birthdate", "please enter a valid birthdate")
	}
	return birthdate, nil
}

// RoundCoordinate keeps two decimals (~1.1 km): enough for matching, too coarse to locate a home.
func RoundCoordinate(value float64) float64 {
	return math.Round(value*100) / 100
}

// ApproximateDistanceKm turns an exact distance into a coarse, display-safe value:
// at least 1 km, whole kilometres under 10 km, then steps of 5 km.
func ApproximateDistanceKm(distance float64) int {
	if math.IsNaN(distance) || distance < 1.5 {
		return 1
	}
	if distance < 10 {
		return int(math.Round(distance))
	}
	return int(math.Round(distance/5) * 5)
}

// CleanText trims, collapses control characters and enforces a rune limit.
func CleanText(value string, maxRunes int, field string, multiline bool) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' && multiline {
			return r
		}
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	cleaned = strings.TrimSpace(cleaned)
	if utf8.RuneCountInString(cleaned) > maxRunes {
		return "", httpx.BadRequest("invalid_"+field, field+" is too long")
	}
	return cleaned, nil
}

// ValidateFirstName accepts letters, spaces, hyphens and apostrophes.
func ValidateFirstName(raw string) (string, error) {
	name, err := CleanText(raw, MaxFirstNameRune, "firstName", false)
	if err != nil {
		return "", err
	}
	if name == "" {
		return "", httpx.BadRequest("invalid_firstName", "first name is required")
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && r != ' ' && r != '-' && r != '\'' && r != '’' {
			return "", httpx.BadRequest("invalid_firstName", "first name may only contain letters")
		}
	}
	return name, nil
}

func ValidGender(gender string) bool {
	for _, g := range Genders {
		if g == gender {
			return true
		}
	}
	return false
}

// NormalizeGenders validates and de-duplicates a list of genders, keeping a stable order.
func NormalizeGenders(values []string) ([]string, error) {
	seen := map[string]bool{}
	for _, v := range values {
		v = strings.TrimSpace(v)
		if !ValidGender(v) {
			return nil, httpx.BadRequest("invalid_interestedIn", "unknown gender preference")
		}
		seen[v] = true
	}
	out := make([]string, 0, len(seen))
	for _, g := range Genders {
		if seen[g] {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return nil, httpx.BadRequest("invalid_interestedIn", "choose at least one preference")
	}
	return out, nil
}

// NormalizeInterestIDs de-duplicates ids and enforces the maximum count.
func NormalizeInterestIDs(ids []int) ([]int, error) {
	seen := map[int]bool{}
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || id > math.MaxInt16 {
			return nil, httpx.BadRequest("invalid_interests", "unknown interest")
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) > MaxInterests {
		return nil, httpx.BadRequest("invalid_interests", "choose up to 10 interests")
	}
	return out, nil
}

func ValidateCoordinates(lat, lng float64) error {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) ||
		lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return httpx.BadRequest("invalid_location", "invalid coordinates")
	}
	return nil
}
