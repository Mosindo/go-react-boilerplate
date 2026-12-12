package profiles

import (
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrProfileNotFound    = errors.New("profile not found")
	ErrInvalidFirstName   = errors.New("first name must be 1 to 40 letters")
	ErrInvalidBirthdate   = errors.New("birthdate must be a valid date (YYYY-MM-DD)")
	ErrUnderage           = errors.New("you must be at least 18 years old to use Lueur")
	ErrInvalidAge         = errors.New("please enter a realistic birthdate")
	ErrInvalidGender      = errors.New("gender must be woman, man or nonbinary")
	ErrBioTooLong         = errors.New("bio must be 500 characters or less")
	ErrCityTooLong        = errors.New("city must be 80 characters or less")
	ErrTooManyInterests   = errors.New("choose up to 10 interests")
	ErrUnknownInterest    = errors.New("unknown interest")
	ErrInvalidPreferences = errors.New("preferences are invalid: pick at least one gender, ages between 18 and 100 and a distance between 1 and 500 km")
	ErrInvalidLocation    = errors.New("invalid coordinates")
)

// AgeOn returns the age in full years at the given date.
func AgeOn(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// ParseBirthdate validates a YYYY-MM-DD birthdate against the age rules.
func ParseBirthdate(raw string, now time.Time) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, ErrInvalidBirthdate
	}
	if t.After(now) {
		return time.Time{}, ErrInvalidBirthdate
	}
	age := AgeOn(t, now)
	if age < MinAge {
		return time.Time{}, ErrUnderage
	}
	if age > MaxAge {
		return time.Time{}, ErrInvalidAge
	}
	return t, nil
}

// NormalizeFirstName trims and validates a first name (letters, spaces,
// hyphens and apostrophes only, which also blocks contact details/URLs).
func NormalizeFirstName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	n := utf8.RuneCountInString(name)
	if n == 0 || n > MaxFirstNameLen {
		return "", ErrInvalidFirstName
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsMark(r) && r != ' ' && r != '-' && r != '\'' && r != '’' {
			return "", ErrInvalidFirstName
		}
	}
	return name, nil
}

// NormalizeText trims surrounding whitespace, drops control characters
// (except newlines) and enforces a rune limit.
func NormalizeText(raw string, max int, tooLong error) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(raw))
	if utf8.RuneCountInString(cleaned) > max {
		return "", tooLong
	}
	return cleaned, nil
}

func ValidGender(g string) bool {
	return slices.Contains(Genders, g)
}

// NormalizePreferences validates and de-duplicates preferences.
func NormalizePreferences(p Preferences) (Preferences, error) {
	seen := map[string]bool{}
	genders := make([]string, 0, len(p.InterestedIn))
	for _, g := range p.InterestedIn {
		g = strings.ToLower(strings.TrimSpace(g))
		if !ValidGender(g) {
			return Preferences{}, ErrInvalidPreferences
		}
		if !seen[g] {
			seen[g] = true
			genders = append(genders, g)
		}
	}
	if len(genders) == 0 || p.MinAge < MinAge || p.MaxAge > MaxAge || p.MinAge > p.MaxAge ||
		p.MaxDistanceKm < 1 || p.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, ErrInvalidPreferences
	}
	slices.Sort(genders)
	return Preferences{InterestedIn: genders, MinAge: p.MinAge, MaxAge: p.MaxAge, MaxDistanceKm: p.MaxDistanceKm}, nil
}

// DefaultPreferences derives sensible defaults from the user's own age.
func DefaultPreferences(age int) Preferences {
	minAge := max(MinAge, age-defaultAgeWindow)
	maxAge := min(MaxAge, age+defaultAgeWindow)
	return Preferences{InterestedIn: slices.Clone(Genders), MinAge: minAge, MaxAge: maxAge, MaxDistanceKm: DefaultDistance}
}

// NormalizeInterestIDs de-duplicates and bounds interest ids.
func NormalizeInterestIDs(ids []int) ([]int, error) {
	seen := map[int]bool{}
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, ErrUnknownInterest
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if len(out) > MaxInterests {
		return nil, ErrTooManyInterests
	}
	return out, nil
}
