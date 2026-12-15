package profiles

import (
	"errors"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrProfileNotFound    = errors.New("profile not found")
	ErrInvalidFirstName   = errors.New("invalid first name")
	ErrInvalidBirthdate   = errors.New("invalid birthdate")
	ErrUnderage           = errors.New("you must be at least 18")
	ErrBirthdateLocked    = errors.New("birthdate cannot be changed")
	ErrInvalidGender      = errors.New("invalid gender")
	ErrTextTooLong        = errors.New("text too long")
	ErrInvalidInterests   = errors.New("invalid interests")
	ErrInvalidPreferences = errors.New("invalid preferences")
	ErrInvalidLocation    = errors.New("invalid location")
)

// AgeOn returns the age in whole years at date now.
func AgeOn(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// ParseBirthdate validates an ISO date and the product age rules.
func ParseBirthdate(raw string, now time.Time) (time.Time, error) {
	d, err := time.Parse(birthdateLayout, strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, ErrInvalidBirthdate
	}
	if d.After(now) {
		return time.Time{}, ErrInvalidBirthdate
	}
	age := AgeOn(d, now)
	if age < MinAge {
		return time.Time{}, ErrUnderage
	}
	if age > MaxAge+20 {
		return time.Time{}, ErrInvalidBirthdate
	}
	return d, nil
}

// cleanText trims, collapses control characters and enforces a rune limit.
func cleanText(raw string, maxRunes int, multiline bool) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if r == '\n' && multiline {
			b.WriteRune(r)
			continue
		}
		if unicode.IsControl(r) {
			b.WriteRune(' ')
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if multiline {
		// At most two consecutive line breaks.
		for strings.Contains(out, "\n\n\n") {
			out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
		}
	}
	if utf8.RuneCountInString(out) > maxRunes {
		return "", ErrTextTooLong
	}
	return out, nil
}

// NormalizeFirstName accepts letters, spaces, hyphens and apostrophes only.
func NormalizeFirstName(raw string) (string, error) {
	name, err := cleanText(raw, MaxNameRunes, false)
	if err != nil || name == "" {
		return "", ErrInvalidFirstName
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || unicode.IsMark(r) || r == ' ' || r == '-' || r == '\'' || r == '’') {
			return "", ErrInvalidFirstName
		}
	}
	return strings.Join(strings.Fields(name), " "), nil
}

// ValidateProfile normalizes a profile upsert request.
func ValidateProfile(req UpsertProfileRequest, now time.Time) (ProfileInput, error) {
	var in ProfileInput
	var err error
	if in.FirstName, err = NormalizeFirstName(req.FirstName); err != nil {
		return ProfileInput{}, err
	}
	if in.Birthdate, err = ParseBirthdate(req.Birthdate, now); err != nil {
		return ProfileInput{}, err
	}
	in.Gender = strings.ToLower(strings.TrimSpace(req.Gender))
	if !slices.Contains(Genders, in.Gender) {
		return ProfileInput{}, ErrInvalidGender
	}
	if in.Bio, err = cleanText(req.Bio, MaxBioRunes, true); err != nil {
		return ProfileInput{}, err
	}
	if in.JobTitle, err = cleanText(req.JobTitle, MaxJobRunes, false); err != nil {
		return ProfileInput{}, err
	}
	if in.City, err = cleanText(req.City, MaxCityRunes, false); err != nil {
		return ProfileInput{}, err
	}
	seen := map[int]bool{}
	for _, id := range req.InterestIDs {
		if id <= 0 || id > 32767 || seen[id] {
			return ProfileInput{}, ErrInvalidInterests
		}
		seen[id] = true
		in.InterestIDs = append(in.InterestIDs, id)
	}
	if len(in.InterestIDs) > MaxInterests {
		return ProfileInput{}, ErrInvalidInterests
	}
	return in, nil
}

// ValidatePreferences normalizes discovery preferences.
func ValidatePreferences(req UpdatePreferencesRequest) (Preferences, error) {
	seen := map[string]bool{}
	var interested []string
	for _, g := range req.InterestedIn {
		g = strings.ToLower(strings.TrimSpace(g))
		if !slices.Contains(Genders, g) || seen[g] {
			return Preferences{}, ErrInvalidPreferences
		}
		seen[g] = true
		interested = append(interested, g)
	}
	if len(interested) == 0 {
		return Preferences{}, ErrInvalidPreferences
	}
	slices.Sort(interested)
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.MaxDistanceKm < MinDistanceKm || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, ErrInvalidPreferences
	}
	return Preferences{
		InterestedIn:  interested,
		AgeMin:        req.AgeMin,
		AgeMax:        req.AgeMax,
		MaxDistanceKm: req.MaxDistanceKm,
	}, nil
}

// RoundCoordinates validates and coarsens a position to a ~1 km grid. The
// precise position is never stored.
func RoundCoordinates(lat, lng float64) (float64, float64, error) {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return 0, 0, ErrInvalidLocation
	}
	return math.Round(lat*coordinateFactor) / coordinateFactor, math.Round(lng*coordinateFactor) / coordinateFactor, nil
}

// PairJitterKm returns a stable offset in [-0.9, 0.9] km for a viewer/target
// pair. Added before rounding, it blurs the bucket boundaries a trilateration
// attempt would rely on, while staying constant so the UI does not flicker.
func PairJitterKm(viewerID, targetID string) float64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(viewerID))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(targetID))
	return (float64(h.Sum64()%1801)/1000.0 - 0.9)
}

// ApproximateDistance turns an exact distance into a coarse, privacy-friendly
// value: at least 2 km, whole km under 10 km, then multiples of 5 km.
func ApproximateDistance(km float64) int {
	if km < 2 {
		return 2
	}
	if km < 10 {
		return int(math.Round(km))
	}
	return int(math.Round(km/5) * 5)
}
