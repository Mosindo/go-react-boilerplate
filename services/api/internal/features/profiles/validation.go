package profiles

import (
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	MinimumAge       = 18
	MaximumAge       = 99
	MaxBioRunes      = 500
	MaxNameRunes     = 40
	MaxCityRunes     = 80
	MaxInterests     = 8
	MaxDistanceKm    = 500
	DefaultMaxDistKm = 50
)

var (
	ErrInvalidFirstName   = errors.New("invalid first name")
	ErrInvalidBirthdate   = errors.New("invalid birthdate")
	ErrTooYoung           = errors.New("members must be at least 18")
	ErrInvalidGender      = errors.New("invalid gender")
	ErrBioTooLong         = errors.New("bio too long")
	ErrTooManyInterests   = errors.New("too many interests")
	ErrUnknownInterest    = errors.New("unknown interest")
	ErrInvalidPreferences = errors.New("invalid preferences")
	ErrInvalidLocation    = errors.New("invalid location")
)

// AgeOn returns the age in full years at the given date.
func AgeOn(birthdate, today time.Time) int {
	age := today.Year() - birthdate.Year()
	if today.Month() < birthdate.Month() || (today.Month() == birthdate.Month() && today.Day() < birthdate.Day()) {
		age--
	}
	return age
}

// ParseBirthdate validates a YYYY-MM-DD birthdate for an adult member.
func ParseBirthdate(raw string, today time.Time) (time.Time, error) {
	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, ErrInvalidBirthdate
	}
	if birthdate.After(today) {
		return time.Time{}, ErrInvalidBirthdate
	}
	age := AgeOn(birthdate, today)
	if age < MinimumAge {
		return time.Time{}, ErrTooYoung
	}
	if age > MaximumAge+21 {
		return time.Time{}, ErrInvalidBirthdate
	}
	return birthdate, nil
}

// NormalizeFirstName trims and validates a first name: letters plus inner
// spaces, hyphens and apostrophes.
func NormalizeFirstName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	length := utf8.RuneCountInString(name)
	if length == 0 || length > MaxNameRunes {
		return "", ErrInvalidFirstName
	}
	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.Is(unicode.Mn, r):
			hasLetter = true
		case r == ' ' || r == '-' || r == '\'' || r == '’' || r == '.':
		default:
			return "", ErrInvalidFirstName
		}
	}
	if !hasLetter {
		return "", ErrInvalidFirstName
	}
	return name, nil
}

// NormalizeText trims, removes control characters and limits length.
func NormalizeText(raw string, maxRunes int) (string, bool) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, raw)
	cleaned = strings.TrimSpace(cleaned)
	return cleaned, utf8.RuneCountInString(cleaned) <= maxRunes
}

func ValidGender(g string) bool {
	for _, v := range Genders {
		if v == g {
			return true
		}
	}
	return false
}

// NormalizeInterests deduplicates and bounds the interest slugs.
func NormalizeInterests(raw []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, slug := range raw {
		s := strings.ToLower(strings.TrimSpace(slug))
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	if len(out) > MaxInterests {
		return nil, ErrTooManyInterests
	}
	return out, nil
}

// NormalizePreferences validates discovery preferences.
func NormalizePreferences(in PreferencesInput) (Preferences, error) {
	seen := map[string]bool{}
	genders := make([]string, 0, len(in.InterestedIn))
	for _, g := range in.InterestedIn {
		g = strings.ToLower(strings.TrimSpace(g))
		if !ValidGender(g) {
			return Preferences{}, ErrInvalidPreferences
		}
		if !seen[g] {
			seen[g] = true
			genders = append(genders, g)
		}
	}
	if len(genders) == 0 {
		return Preferences{}, ErrInvalidPreferences
	}
	if in.MinAge < MinimumAge || in.MaxAge > MaximumAge || in.MinAge > in.MaxAge {
		return Preferences{}, ErrInvalidPreferences
	}
	if in.MaxDistanceKm < 1 || in.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, ErrInvalidPreferences
	}
	return Preferences{
		InterestedIn:  genders,
		MinAge:        in.MinAge,
		MaxAge:        in.MaxAge,
		MaxDistanceKm: in.MaxDistanceKm,
	}, nil
}
