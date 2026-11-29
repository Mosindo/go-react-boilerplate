package profiles

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ValidationError reports a single invalid field in a user-friendly way.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, message string) error { return &ValidationError{Field: field, Message: message} }

// AgeOn returns the age in full years at the given date.
func AgeOn(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// cleanText removes control characters (keeping newlines when allowed),
// collapses runs of spaces and trims.
func cleanText(raw string, allowNewlines bool) string {
	var b strings.Builder
	b.Grow(len(raw))
	lastSpace := false
	newlines := 0
	for _, r := range raw {
		switch {
		case r == '\n' && allowNewlines:
			if newlines < 2 {
				b.WriteRune('\n')
			}
			newlines++
			lastSpace = false
			continue
		case r == '\r':
			continue
		case unicode.IsSpace(r):
			if !lastSpace {
				b.WriteRune(' ')
			}
			lastSpace = true
			continue
		case unicode.IsControl(r) || r == 0x200B || r == 0xFEFF:
			continue
		}
		b.WriteRune(r)
		lastSpace = false
		newlines = 0
	}
	lines := strings.Split(b.String(), "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func validName(name string) bool {
	if name == "" {
		return false
	}
	letters := 0
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) || unicode.Is(unicode.Mn, r):
			letters++
		case r == ' ' || r == '-' || r == '\'' || r == 0x2019 || r == '.':
		default:
			return false
		}
	}
	return letters > 0
}

// NormalizeProfile validates a profile payload against product rules: adults
// only (18+), bounded text lengths, known enums and at most 10 interests.
func NormalizeProfile(req UpsertProfileRequest, now time.Time) (ProfileInput, error) {
	in := ProfileInput{
		FirstName:        cleanText(req.FirstName, false),
		Gender:           req.Gender,
		Bio:              cleanText(req.Bio, true),
		JobTitle:         cleanText(req.JobTitle, false),
		Education:        cleanText(req.Education, false),
		City:             cleanText(req.City, false),
		HeightCm:         req.HeightCm,
		RelationshipGoal: req.RelationshipGoal,
		InterestIDs:      req.InterestIDs,
	}
	if !validName(in.FirstName) || utf8.RuneCountInString(in.FirstName) > MaxNameRunes {
		return ProfileInput{}, invalid("firstName", "first name must be 1-40 letters")
	}
	birthdate, err := time.Parse("2006-01-02", req.Birthdate)
	if err != nil {
		return ProfileInput{}, invalid("birthdate", "birthdate must be YYYY-MM-DD")
	}
	age := AgeOn(birthdate, now)
	if age < MinAge {
		return ProfileInput{}, invalid("birthdate", "you must be at least 18 years old")
	}
	if age > MaxAge {
		return ProfileInput{}, invalid("birthdate", "please enter a valid birthdate")
	}
	in.Birthdate = birthdate
	if !contains(Genders, in.Gender) {
		return ProfileInput{}, invalid("gender", "unknown gender")
	}
	if utf8.RuneCountInString(in.Bio) > MaxBioRunes {
		return ProfileInput{}, invalid("bio", "bio must be 500 characters or less")
	}
	if utf8.RuneCountInString(in.JobTitle) > MaxJobRunes {
		return ProfileInput{}, invalid("jobTitle", "job title must be 60 characters or less")
	}
	if utf8.RuneCountInString(in.Education) > MaxSchoolRunes {
		return ProfileInput{}, invalid("education", "education must be 80 characters or less")
	}
	if utf8.RuneCountInString(in.City) > MaxCityRunes {
		return ProfileInput{}, invalid("city", "city must be 60 characters or less")
	}
	if in.HeightCm != nil && (*in.HeightCm < 120 || *in.HeightCm > 230) {
		return ProfileInput{}, invalid("heightCm", "height must be between 120 and 230 cm")
	}
	if in.RelationshipGoal != nil && !contains(RelationshipGoals, *in.RelationshipGoal) {
		return ProfileInput{}, invalid("relationshipGoal", "unknown relationship goal")
	}
	if len(in.InterestIDs) > MaxInterests {
		return ProfileInput{}, invalid("interestIds", "choose up to 10 interests")
	}
	seen := make(map[int]struct{}, len(in.InterestIDs))
	for _, id := range in.InterestIDs {
		if _, dup := seen[id]; dup || id <= 0 {
			return ProfileInput{}, invalid("interestIds", "interests must be unique")
		}
		seen[id] = struct{}{}
	}
	if in.InterestIDs == nil {
		in.InterestIDs = []int{}
	}
	return in, nil
}

func NormalizePreferences(req PreferencesRequest) (Preferences, error) {
	if len(req.InterestedIn) == 0 {
		return Preferences{}, invalid("interestedIn", "choose at least one option")
	}
	seen := map[string]struct{}{}
	for _, g := range req.InterestedIn {
		if !contains(Genders, g) {
			return Preferences{}, invalid("interestedIn", "unknown gender")
		}
		if _, dup := seen[g]; dup {
			return Preferences{}, invalid("interestedIn", "options must be unique")
		}
		seen[g] = struct{}{}
	}
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, invalid("ageRange", "age range must be within 18-99")
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > 500 {
		return Preferences{}, invalid("maxDistanceKm", "distance must be between 1 and 500 km")
	}
	return Preferences{
		InterestedIn:  req.InterestedIn,
		AgeMin:        req.AgeMin,
		AgeMax:        req.AgeMax,
		MaxDistanceKm: req.MaxDistanceKm,
	}, nil
}

// RoundCoordinate keeps two decimals (about 1.1 km). Exact positions are
// never stored.
func RoundCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

// ApproxDistanceKm rounds a distance up to whole kilometres with a floor of 1
// ("1 km" also covers "same neighbourhood"), limiting trilateration accuracy.
func ApproxDistanceKm(d float64) int {
	if d <= 1 {
		return 1
	}
	return int(math.Ceil(d))
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}
