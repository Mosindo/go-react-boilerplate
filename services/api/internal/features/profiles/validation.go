package profiles

import (
	"errors"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	MinAge           = 18
	MaxAge           = 100
	MaxInterests     = 10
	maxFirstNameLen  = 40
	maxBioLen        = 500
	maxJobTitleLen   = 60
	maxCityLen       = 80
	maxDistanceLimit = 500
)

var (
	ErrInvalidFirstName   = errors.New("first name must be 1-40 letters")
	ErrInvalidBirthdate   = errors.New("birthdate must be a valid YYYY-MM-DD date")
	ErrUnderage           = errors.New("you must be at least 18 years old")
	ErrInvalidGender      = errors.New("invalid gender")
	ErrTextTooLong        = errors.New("text too long")
	ErrTooManyInterests   = errors.New("too many interests")
	ErrUnknownInterest    = errors.New("unknown interest")
	ErrInvalidLocation    = errors.New("invalid coordinates")
	ErrInvalidPreferences = errors.New("invalid preferences")
)

func isGender(v string) bool {
	for _, g := range Genders {
		if g == v {
			return true
		}
	}
	return false
}

// cleanText trims, collapses control characters and enforces a rune limit.
func cleanText(raw string, max int, multiline bool) (string, error) {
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
		for strings.Contains(out, "\n\n\n") {
			out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
		}
	}
	if utf8.RuneCountInString(out) > max {
		return "", ErrTextTooLong
	}
	return out, nil
}

func ValidateFirstName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	n := utf8.RuneCountInString(name)
	if n < 1 || n > maxFirstNameLen {
		return "", ErrInvalidFirstName
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || r == ' ' || r == '-' || r == '\'' || r == '’') {
			return "", ErrInvalidFirstName
		}
	}
	return name, nil
}

func ParseBirthdate(raw string, now time.Time) (time.Time, error) {
	d, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, ErrInvalidBirthdate
	}
	age := AgeAt(d, now)
	if age < MinAge {
		return time.Time{}, ErrUnderage
	}
	if age > MaxAge || d.After(now) {
		return time.Time{}, ErrInvalidBirthdate
	}
	return d, nil
}

// AgeAt returns the age in full years at the given instant.
func AgeAt(birthdate, now time.Time) int {
	y, m, d := now.Date()
	age := y - birthdate.Year()
	if m < birthdate.Month() || (m == birthdate.Month() && d < birthdate.Day()) {
		age--
	}
	return age
}

func ValidateInterestIDs(ids []int) ([]int, error) {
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

// RoundCoordinate keeps two decimals (~1.1 km): enough for matching by
// distance, too coarse to locate someone's home.
func RoundCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

func ValidateLocation(lat, lng float64) (float64, float64, error) {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return 0, 0, ErrInvalidLocation
	}
	return RoundCoordinate(lat), RoundCoordinate(lng), nil
}

func ValidatePreferences(req UpdatePreferencesRequest) (Preferences, error) {
	seen := map[string]bool{}
	interested := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		if !isGender(g) {
			return Preferences{}, ErrInvalidPreferences
		}
		if !seen[g] {
			seen[g] = true
			interested = append(interested, g)
		}
	}
	if len(interested) == 0 {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.AgeMin < MinAge || req.AgeMax > 99 || req.AgeMin > req.AgeMax {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > maxDistanceLimit {
		return Preferences{}, ErrInvalidPreferences
	}
	return Preferences{InterestedIn: interested, AgeMin: req.AgeMin, AgeMax: req.AgeMax, MaxDistanceKm: req.MaxDistanceKm}, nil
}

func ValidatePatch(req UpdateProfileRequest, now time.Time) (ProfilePatch, error) {
	var p ProfilePatch
	if req.FirstName != nil {
		v, err := ValidateFirstName(*req.FirstName)
		if err != nil {
			return p, err
		}
		p.FirstName = &v
	}
	if req.Birthdate != nil {
		d, err := ParseBirthdate(*req.Birthdate, now)
		if err != nil {
			return p, err
		}
		p.Birthdate = &d
	}
	if req.Gender != nil {
		if !isGender(*req.Gender) {
			return p, ErrInvalidGender
		}
		g := *req.Gender
		p.Gender = &g
	}
	for _, f := range []struct {
		in        *string
		out       **string
		max       int
		multiline bool
	}{
		{req.Bio, &p.Bio, maxBioLen, true},
		{req.JobTitle, &p.JobTitle, maxJobTitleLen, false},
		{req.City, &p.City, maxCityLen, false},
	} {
		if f.in == nil {
			continue
		}
		v, err := cleanText(*f.in, f.max, f.multiline)
		if err != nil {
			return p, err
		}
		*f.out = &v
	}
	if req.InterestIDs != nil {
		ids, err := ValidateInterestIDs(*req.InterestIDs)
		if err != nil {
			return p, err
		}
		p.InterestIDs = &ids
	}
	return p, nil
}

// missingFields lists what blocks a profile from being complete.
func missingFields(p storedProfile, photoCount int) []string {
	missing := []string{}
	if p.FirstName == "" {
		missing = append(missing, "firstName")
	}
	if p.Birthdate == nil {
		missing = append(missing, "birthdate")
	}
	if p.Gender == nil {
		missing = append(missing, "gender")
	}
	if photoCount == 0 {
		missing = append(missing, "photos")
	}
	return missing
}
