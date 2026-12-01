package profiles

import (
	"errors"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidFirstName   = errors.New("first name must be 1-40 letters")
	ErrInvalidBirthdate   = errors.New("birthdate must be a valid YYYY-MM-DD date")
	ErrUnderage           = errors.New("you must be at least 18 years old")
	ErrInvalidGender      = errors.New("invalid gender")
	ErrInvalidGoal        = errors.New("invalid relationship goal")
	ErrTextTooLong        = errors.New("text field too long")
	ErrTooManyInterests   = errors.New("too many interests")
	ErrInvalidLocation    = errors.New("invalid coordinates")
	ErrInvalidPreferences = errors.New("invalid preferences")
)

// AgeOn returns the age in full years at date `now`.
func AgeOn(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

func contains(values []string, v string) bool {
	for _, item := range values {
		if item == v {
			return true
		}
	}
	return false
}

// normalizeText trims, collapses control characters and enforces a rune limit.
func normalizeText(v string, maxRunes int, singleLine bool) (string, error) {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\n' && !singleLine {
			return r
		}
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, v)
	cleaned = strings.TrimSpace(cleaned)
	if utf8.RuneCountInString(cleaned) > maxRunes {
		return "", ErrTextTooLong
	}
	return cleaned, nil
}

// ValidateProfile normalises and validates user-provided profile fields.
func ValidateProfile(req UpsertProfileRequest, now time.Time) (ProfileInput, error) {
	firstName, err := normalizeText(req.FirstName, MaxFirstNameRunes, true)
	if err != nil || firstName == "" {
		return ProfileInput{}, ErrInvalidFirstName
	}
	for _, r := range firstName {
		if !(unicode.IsLetter(r) || r == ' ' || r == '-' || r == '\'' || r == '’') {
			return ProfileInput{}, ErrInvalidFirstName
		}
	}

	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(req.Birthdate))
	if err != nil {
		return ProfileInput{}, ErrInvalidBirthdate
	}
	age := AgeOn(birthdate, now)
	if age < MinAge {
		return ProfileInput{}, ErrUnderage
	}
	if age > 120 {
		return ProfileInput{}, ErrInvalidBirthdate
	}

	gender := strings.ToLower(strings.TrimSpace(req.Gender))
	if !contains(Genders, gender) {
		return ProfileInput{}, ErrInvalidGender
	}

	goal := strings.ToLower(strings.TrimSpace(req.RelationshipGoal))
	if goal == "" {
		goal = "unsure"
	}
	if !contains(RelationshipGoals, goal) {
		return ProfileInput{}, ErrInvalidGoal
	}

	bio, err := normalizeText(req.Bio, MaxBioRunes, false)
	if err != nil {
		return ProfileInput{}, err
	}
	occupation, err := normalizeText(req.Occupation, MaxOccupationRunes, true)
	if err != nil {
		return ProfileInput{}, err
	}
	city, err := normalizeText(req.City, MaxCityRunes, true)
	if err != nil {
		return ProfileInput{}, err
	}

	seen := make(map[string]struct{}, len(req.Interests))
	interests := make([]string, 0, len(req.Interests))
	for _, slug := range req.Interests {
		s := strings.ToLower(strings.TrimSpace(slug))
		if s == "" {
			continue
		}
		if _, dup := seen[s]; dup {
			continue
		}
		seen[s] = struct{}{}
		interests = append(interests, s)
	}
	if len(interests) > MaxInterests {
		return ProfileInput{}, ErrTooManyInterests
	}

	return ProfileInput{
		FirstName:        firstName,
		Birthdate:        birthdate,
		Gender:           gender,
		Bio:              bio,
		Occupation:       occupation,
		RelationshipGoal: goal,
		City:             city,
		Interests:        interests,
	}, nil
}

// CoarsenCoordinates validates and rounds coordinates to 2 decimals
// (~1.1 km) so the exact position is never stored.
func CoarsenCoordinates(lat, lng float64) (float64, float64, error) {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return 0, 0, ErrInvalidLocation
	}
	return math.Round(lat*100) / 100, math.Round(lng*100) / 100, nil
}

// ApproximateDistanceKm blurs a distance so it cannot be used to
// triangulate someone: at least 1 km, rounded to 1 km under 10 km, to 5 km
// under 100 km and to 10 km beyond.
func ApproximateDistanceKm(km float64) int {
	switch {
	case km < 1.5:
		return 1
	case km < 10:
		return int(math.Round(km))
	case km < 100:
		return int(math.Round(km/5) * 5)
	default:
		return int(math.Round(km/10) * 10)
	}
}

// ValidatePreferences normalises discovery preferences.
func ValidatePreferences(req PreferencesRequest) (Preferences, error) {
	seen := map[string]struct{}{}
	interested := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		v := strings.ToLower(strings.TrimSpace(g))
		if !contains(Genders, v) {
			return Preferences{}, ErrInvalidPreferences
		}
		if _, dup := seen[v]; dup {
			continue
		}
		seen[v] = struct{}{}
		interested = append(interested, v)
	}
	if len(interested) == 0 {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.MinAge < MinAge || req.MaxAge > MaxAge || req.MinAge > req.MaxAge {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.MaxDistanceKm < MinDistanceKm || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.Discoverable == nil || req.ShowDistance == nil {
		return Preferences{}, ErrInvalidPreferences
	}
	return Preferences{
		InterestedIn:  interested,
		MinAge:        req.MinAge,
		MaxAge:        req.MaxAge,
		MaxDistanceKm: req.MaxDistanceKm,
		Discoverable:  *req.Discoverable,
		ShowDistance:  *req.ShowDistance,
	}, nil
}

// DefaultPreferences is used until the member saves their own.
func DefaultPreferences() Preferences {
	return Preferences{
		InterestedIn:  append([]string(nil), Genders...),
		MinAge:        MinAge,
		MaxAge:        MaxAge,
		MaxDistanceKm: 50,
		Discoverable:  true,
		ShowDistance:  true,
	}
}
