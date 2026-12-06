package profiles

import (
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidFirstName  = errors.New("invalid first name")
	ErrInvalidBirthDate  = errors.New("invalid birth date")
	ErrUnderage          = errors.New("user must be an adult")
	ErrInvalidGender     = errors.New("invalid gender")
	ErrInvalidLookingFor = errors.New("invalid looking for")
	ErrInvalidPreference = errors.New("invalid discovery preferences")
	ErrTextTooLong       = errors.New("text too long")
	ErrInvalidInterests  = errors.New("invalid interests")
	ErrInvalidLocation   = errors.New("invalid location")
)

// Age returns the age in full years at `now`.
func Age(birthDate, now time.Time) int {
	years := now.Year() - birthDate.Year()
	if now.Month() < birthDate.Month() || (now.Month() == birthDate.Month() && now.Day() < birthDate.Day()) {
		years--
	}
	return years
}

// ValidateUpsert normalizes and validates a profile update. All business rules
// are enforced here, server side, regardless of what the client checked.
func ValidateUpsert(req UpsertRequest, now time.Time) (Input, error) {
	firstName := collapseSpaces(req.FirstName)
	if !validFirstName(firstName) {
		return Input{}, ErrInvalidFirstName
	}

	birthDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.BirthDate))
	if err != nil || birthDate.After(now) {
		return Input{}, ErrInvalidBirthDate
	}
	age := Age(birthDate, now)
	if age < MinAge {
		return Input{}, ErrUnderage
	}
	if age > MaxAge+20 {
		return Input{}, ErrInvalidBirthDate
	}

	gender := strings.TrimSpace(req.Gender)
	if !slices.Contains(Genders, gender) {
		return Input{}, ErrInvalidGender
	}

	lookingFor := strings.TrimSpace(req.LookingFor)
	if lookingFor == "" {
		lookingFor = "unsure"
	}
	if !slices.Contains(LookingFors, lookingFor) {
		return Input{}, ErrInvalidLookingFor
	}

	interestedIn := uniqueTrimmed(req.InterestedIn)
	if len(interestedIn) == 0 || len(interestedIn) > len(Genders) {
		return Input{}, ErrInvalidPreference
	}
	for _, g := range interestedIn {
		if !slices.Contains(Genders, g) {
			return Input{}, ErrInvalidPreference
		}
	}

	ageMin, ageMax := req.AgeMin, req.AgeMax
	if ageMin == 0 {
		ageMin = MinAge
	}
	if ageMax == 0 {
		ageMax = MaxAge
	}
	if ageMin < MinAge || ageMax > MaxAge || ageMin > ageMax {
		return Input{}, ErrInvalidPreference
	}

	distance := req.MaxDistanceKm
	if distance == 0 {
		distance = DefaultDistance
	}
	if distance < MinDistanceKm || distance > MaxDistanceKm {
		return Input{}, ErrInvalidPreference
	}

	bio := cleanMultiline(req.Bio)
	jobTitle := collapseSpaces(req.JobTitle)
	city := collapseSpaces(req.City)
	if utf8.RuneCountInString(bio) > MaxBioRunes ||
		utf8.RuneCountInString(jobTitle) > MaxShortText ||
		utf8.RuneCountInString(city) > MaxShortText {
		return Input{}, ErrTextTooLong
	}

	interests := uniqueTrimmed(req.Interests)
	if len(interests) > MaxInterests {
		return Input{}, ErrInvalidInterests
	}

	return Input{
		FirstName:     firstName,
		BirthDate:     birthDate,
		Gender:        gender,
		Bio:           bio,
		JobTitle:      jobTitle,
		City:          city,
		LookingFor:    lookingFor,
		InterestedIn:  interestedIn,
		AgeMin:        ageMin,
		AgeMax:        ageMax,
		MaxDistanceKm: distance,
		Interests:     interests,
	}, nil
}

// CoarsenLocation validates coordinates and rounds them to ~1 km so the exact
// position of a member is never persisted.
func CoarsenLocation(lat, lon float64) (float64, float64, error) {
	if math.IsNaN(lat) || math.IsNaN(lon) || math.IsInf(lat, 0) || math.IsInf(lon, 0) ||
		lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return 0, 0, ErrInvalidLocation
	}
	return math.Round(lat*locationDecimals) / locationDecimals, math.Round(lon*locationDecimals) / locationDecimals, nil
}

// DistanceKm is the great-circle distance between two points.
func DistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return earthRadiusKm * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// DisplayDistanceKm rounds a distance for display: never below 1 km, so very
// close members cannot be pinpointed.
func DisplayDistanceKm(km float64) int {
	rounded := int(math.Round(km))
	if rounded < 1 {
		return 1
	}
	return rounded
}

func validFirstName(name string) bool {
	n := utf8.RuneCountInString(name)
	if n < 1 || n > MaxFirstName {
		return false
	}
	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case r == ' ' || r == '-' || r == '\'' || r == '’' || r == '.':
		default:
			return false
		}
	}
	return hasLetter
}

func collapseSpaces(s string) string {
	return strings.Join(strings.FieldsFunc(stripControl(s), unicode.IsSpace), " ")
}

func cleanMultiline(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, line := range lines {
		line = collapseSpaces(line)
		if line == "" {
			blank++
			if blank > 1 {
				continue
			}
		} else {
			blank = 0
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func stripControl(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}

func uniqueTrimmed(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
