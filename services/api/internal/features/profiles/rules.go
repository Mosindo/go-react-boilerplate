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
	ErrInvalidFirstName    = errors.New("first name must contain 1 to 40 letters")
	ErrInvalidBirthdate    = errors.New("birthdate must use the YYYY-MM-DD format")
	ErrTooYoung            = errors.New("you must be at least 18 years old")
	ErrInvalidAge          = errors.New("birthdate is not plausible")
	ErrInvalidGender       = errors.New("gender must be woman, man or nonbinary")
	ErrBioTooLong          = errors.New("bio must be 500 characters or fewer")
	ErrJobTooLong          = errors.New("job title must be 80 characters or fewer")
	ErrCityTooLong         = errors.New("city must be 80 characters or fewer")
	ErrTooManyInterests    = errors.New("choose up to 10 interests")
	ErrUnknownInterest     = errors.New("unknown interest")
	ErrInvalidInterestedIn = errors.New("interested in must list at least one valid gender")
	ErrInvalidAgeRange     = errors.New("age range must be between 18 and 99 with min <= max")
	ErrInvalidDistance     = errors.New("max distance must be between 1 and 500 km")
	ErrInvalidLocation     = errors.New("invalid coordinates")
)

// AgeAt returns the age in full years at the given instant.
func AgeAt(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

func ValidGender(g string) bool {
	for _, allowed := range AllGenders {
		if g == allowed {
			return true
		}
	}
	return false
}

// cleanText trims, removes control characters (except newlines when allowed)
// and collapses runs of blank lines.
func cleanText(value string, allowNewlines bool) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(value) {
		if r == '\n' && allowNewlines {
			b.WriteRune(r)
			continue
		}
		if unicode.IsControl(r) {
			if unicode.IsSpace(r) {
				b.WriteRune(' ')
			}
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(out)
}

func normalizeFirstName(raw string) (string, error) {
	name := strings.Join(strings.Fields(cleanText(raw, false)), " ")
	count := utf8.RuneCountInString(name)
	if count == 0 || count > MaxNameRunes {
		return "", ErrInvalidFirstName
	}
	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case r == ' ' || r == '-' || r == '\'' || r == '’' || unicode.Is(unicode.Mn, r):
		default:
			return "", ErrInvalidFirstName
		}
	}
	if !hasLetter {
		return "", ErrInvalidFirstName
	}
	return name, nil
}

func parseBirthdate(raw string, now time.Time) (time.Time, error) {
	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, ErrInvalidBirthdate
	}
	age := AgeAt(birthdate, now)
	if age < MinAge {
		return time.Time{}, ErrTooYoung
	}
	if age > 120 {
		return time.Time{}, ErrInvalidAge
	}
	return birthdate, nil
}

func normalizeProfile(in UpsertProfileInput, now time.Time) (profileRecord, error) {
	name, err := normalizeFirstName(in.FirstName)
	if err != nil {
		return profileRecord{}, err
	}
	birthdate, err := parseBirthdate(in.Birthdate, now)
	if err != nil {
		return profileRecord{}, err
	}
	gender := strings.ToLower(strings.TrimSpace(in.Gender))
	if !ValidGender(gender) {
		return profileRecord{}, ErrInvalidGender
	}
	bio := cleanText(in.Bio, true)
	if utf8.RuneCountInString(bio) > MaxBioRunes {
		return profileRecord{}, ErrBioTooLong
	}
	job := cleanText(in.JobTitle, false)
	if utf8.RuneCountInString(job) > MaxJobRunes {
		return profileRecord{}, ErrJobTooLong
	}
	city := cleanText(in.City, false)
	if utf8.RuneCountInString(city) > MaxCityRunes {
		return profileRecord{}, ErrCityTooLong
	}
	ids, err := normalizeInterestIDs(in.InterestIDs)
	if err != nil {
		return profileRecord{}, err
	}
	return profileRecord{
		FirstName:   name,
		Birthdate:   birthdate,
		Gender:      gender,
		Bio:         bio,
		JobTitle:    job,
		City:        city,
		InterestIDs: ids,
	}, nil
}

func normalizeInterestIDs(ids []int) ([]int, error) {
	seen := make(map[int]struct{}, len(ids))
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, ErrUnknownInterest
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) > MaxInterests {
		return nil, ErrTooManyInterests
	}
	return out, nil
}

func normalizePreferences(in PreferencesInput) (Preferences, error) {
	seen := map[string]struct{}{}
	genders := make([]string, 0, len(in.InterestedIn))
	for _, g := range in.InterestedIn {
		g = strings.ToLower(strings.TrimSpace(g))
		if !ValidGender(g) {
			return Preferences{}, ErrInvalidInterestedIn
		}
		if _, dup := seen[g]; dup {
			continue
		}
		seen[g] = struct{}{}
		genders = append(genders, g)
	}
	if len(genders) == 0 {
		return Preferences{}, ErrInvalidInterestedIn
	}
	if in.MinAge < MinAge || in.MaxAge > MaxAge || in.MinAge > in.MaxAge {
		return Preferences{}, ErrInvalidAgeRange
	}
	if in.MaxDistanceKm < MinDistanceKm || in.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, ErrInvalidDistance
	}
	return Preferences{
		InterestedIn:  genders,
		MinAge:        in.MinAge,
		MaxAge:        in.MaxAge,
		MaxDistanceKm: in.MaxDistanceKm,
	}, nil
}

// CoarsenCoordinate rounds a coordinate to two decimals (~1.1 km) so the exact
// position is never stored.
func CoarsenCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

func validateCoordinates(lat, lng float64) error {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return ErrInvalidLocation
	}
	return nil
}

// RoundDistance turns a precise distance into a coarse, display-only value:
// 1 km minimum, 1 km steps below 10 km, 5 km steps below 50 km, 10 km steps above.
func RoundDistance(km float64) int {
	switch {
	case km < 1.5:
		return 1
	case km < 10:
		return int(math.Round(km))
	case km < 50:
		return int(math.Round(km/5) * 5)
	default:
		return int(math.Round(km/10) * 10)
	}
}
