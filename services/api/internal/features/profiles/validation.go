package profiles

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidFirstName    = errors.New("first name must be 1-40 letters")
	ErrInvalidBirthdate    = errors.New("birthdate must be a valid YYYY-MM-DD date")
	ErrUnderage            = errors.New("you must be at least 18 years old")
	ErrBirthdateLocked     = errors.New("birthdate cannot be changed")
	ErrInvalidGender       = errors.New("invalid gender")
	ErrInvalidGoal         = errors.New("invalid relationship goal")
	ErrBioTooLong          = errors.New("bio must be at most 500 characters")
	ErrOccupationTooLong   = errors.New("occupation must be at most 60 characters")
	ErrCityTooLong         = errors.New("city must be at most 80 characters")
	ErrInvalidInterests    = errors.New("choose up to 10 valid interests")
	ErrInvalidInterestedIn = errors.New("choose at least one valid gender to meet")
	ErrInvalidAgeRange     = errors.New("age range must be between 18 and 99")
	ErrInvalidDistance     = errors.New("distance must be between 1 and 500 km")
	ErrInvalidLocation     = errors.New("invalid coordinates")
)

// Age returns the age in full years at the given instant.
func Age(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// ParseBirthdate validates the format and the 18+ product rule.
func ParseBirthdate(raw string, now time.Time) (time.Time, error) {
	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, ErrInvalidBirthdate
	}
	age := Age(birthdate, now)
	if age < MinAge {
		return time.Time{}, ErrUnderage
	}
	if age > 120 {
		return time.Time{}, ErrInvalidBirthdate
	}
	return birthdate, nil
}

// CleanText trims, collapses control characters and limits newlines.
func CleanText(raw string) string {
	var b strings.Builder
	newlines := 0
	for _, r := range strings.TrimSpace(raw) {
		switch {
		case r == '\n':
			newlines++
			if newlines <= 8 {
				b.WriteRune(r)
			}
		case unicode.IsControl(r):
			b.WriteRune(' ')
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// ValidateFirstName accepts unicode letters, spaces, hyphens and apostrophes.
func ValidateFirstName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	count := utf8.RuneCountInString(name)
	if count < 1 || count > MaxNameRunes {
		return "", ErrInvalidFirstName
	}
	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.Is(unicode.Mn, r):
			hasLetter = true
		case r == ' ' || r == '-' || r == '\'' || r == '’':
		default:
			return "", ErrInvalidFirstName
		}
	}
	if !hasLetter {
		return "", ErrInvalidFirstName
	}
	return name, nil
}

func oneOf(value string, allowed []string) bool {
	for _, a := range allowed {
		if value == a {
			return true
		}
	}
	return false
}

// NormalizeGenders validates a non-empty set of genders and removes duplicates.
func NormalizeGenders(values []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(strings.ToLower(v))
		if !oneOf(v, Genders) {
			return nil, ErrInvalidInterestedIn
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil, ErrInvalidInterestedIn
	}
	return out, nil
}

// NormalizeSlugs removes duplicates and enforces the interests limit.
func NormalizeSlugs(values []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(strings.ToLower(v))
		if v == "" || len(v) > 40 {
			return nil, ErrInvalidInterests
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	if len(out) > MaxInterests {
		return nil, ErrInvalidInterests
	}
	return out, nil
}

func ValidatePreferences(req PreferencesRequest) (Preferences, error) {
	genders, err := NormalizeGenders(req.InterestedIn)
	if err != nil {
		return Preferences{}, err
	}
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, ErrInvalidAgeRange
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, ErrInvalidDistance
	}
	return Preferences{InterestedIn: genders, AgeMin: req.AgeMin, AgeMax: req.AgeMax, MaxDistanceKm: req.MaxDistanceKm}, nil
}
