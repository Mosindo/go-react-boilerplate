package profiles

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/apperr"
)

const (
	MinAge           = 18
	MaxAge           = 99
	maxFirstNameLen  = 40
	maxBioLen        = 500
	maxJobTitleLen   = 80
	maxCityLen       = 80
	MaxInterests     = 10
	minDistanceKm    = 1
	maxDistanceKm    = 500
	birthdateLayout  = "2006-01-02"
	defaultGoal      = "unsure"
	defaultMaxKm     = 50
	defaultAgeMaxGap = 10
)

// Age returns the age in full years at `now`.
func Age(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// ValidateProfile normalizes and validates the editable profile fields.
func ValidateProfile(req UpsertProfileRequest, now time.Time) (ProfileFields, error) {
	firstName := collapseSpaces(req.FirstName)
	if n := utf8.RuneCountInString(firstName); n < 1 || n > maxFirstNameLen {
		return ProfileFields{}, apperr.Validation("invalid_first_name", "first name must be 1 to 40 characters")
	}
	for _, r := range firstName {
		if !(unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || r == ' ' || r == '-' || r == '\'' || r == '’' || r == '.') {
			return ProfileFields{}, apperr.Validation("invalid_first_name", "first name may only contain letters, spaces, hyphens and apostrophes")
		}
	}

	birthdate, err := time.Parse(birthdateLayout, strings.TrimSpace(req.Birthdate))
	if err != nil {
		return ProfileFields{}, apperr.Validation("invalid_birthdate", "birthdate must use the YYYY-MM-DD format")
	}
	age := Age(birthdate, now)
	if age < MinAge {
		return ProfileFields{}, apperr.Validation("underage", "you must be at least 18 years old to use Meetsme")
	}
	if age > 100 || birthdate.Year() < 1900 {
		return ProfileFields{}, apperr.Validation("invalid_birthdate", "please enter a valid birthdate")
	}

	gender := strings.TrimSpace(req.Gender)
	if !slices.Contains(Genders, gender) {
		return ProfileFields{}, apperr.Validation("invalid_gender", "gender must be woman, man or nonbinary")
	}

	goal := strings.TrimSpace(req.RelationshipGoal)
	if goal == "" {
		goal = defaultGoal
	}
	if !slices.Contains(RelationshipGoals, goal) {
		return ProfileFields{}, apperr.Validation("invalid_relationship_goal", "unknown relationship goal")
	}

	bio, err := cleanText(req.Bio, maxBioLen, true, "bio")
	if err != nil {
		return ProfileFields{}, err
	}
	job, err := cleanText(req.JobTitle, maxJobTitleLen, false, "job_title")
	if err != nil {
		return ProfileFields{}, err
	}
	city, err := cleanText(req.City, maxCityLen, false, "city")
	if err != nil {
		return ProfileFields{}, err
	}

	return ProfileFields{
		FirstName:        firstName,
		Birthdate:        birthdate,
		Gender:           gender,
		Bio:              bio,
		JobTitle:         job,
		RelationshipGoal: goal,
		City:             city,
	}, nil
}

// ValidatePreferences normalizes and validates discovery preferences.
func ValidatePreferences(req PreferencesRequest) (Preferences, error) {
	interested := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		g = strings.TrimSpace(g)
		if !slices.Contains(Genders, g) {
			return Preferences{}, apperr.Validation("invalid_interested_in", "interestedIn contains an unknown gender")
		}
		if !slices.Contains(interested, g) {
			interested = append(interested, g)
		}
	}
	if len(interested) == 0 {
		return Preferences{}, apperr.Validation("invalid_interested_in", "choose at least one gender")
	}
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, apperr.Validation("invalid_age_range", "age range must be within 18-99 and min <= max")
	}
	if req.MaxDistanceKm < minDistanceKm || req.MaxDistanceKm > maxDistanceKm {
		return Preferences{}, apperr.Validation("invalid_distance", "distance must be between 1 and 500 km")
	}
	slices.Sort(interested)
	return Preferences{InterestedIn: interested, AgeMin: req.AgeMin, AgeMax: req.AgeMax, MaxDistanceKm: req.MaxDistanceKm}, nil
}

// ValidateInterestSlugs deduplicates and bounds the interest selection.
func ValidateInterestSlugs(slugs []string) ([]string, error) {
	out := make([]string, 0, len(slugs))
	for _, s := range slugs {
		s = strings.TrimSpace(strings.ToLower(s))
		if s == "" || len(s) > 40 {
			return nil, apperr.Validation("invalid_interest", "unknown interest")
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	if len(out) > MaxInterests {
		return nil, apperr.Validation("too_many_interests", "choose up to 10 interests")
	}
	return out, nil
}

// DefaultPreferences derives sensible defaults when a profile is created.
func DefaultPreferences(age int) Preferences {
	minAge := max(MinAge, age-defaultAgeMaxGap)
	maxAge := min(MaxAge, age+defaultAgeMaxGap)
	return Preferences{InterestedIn: slices.Clone(Genders), AgeMin: minAge, AgeMax: maxAge, MaxDistanceKm: defaultMaxKm}
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// cleanText trims, rejects control characters (newlines optionally allowed)
// and enforces a rune limit.
func cleanText(s string, maxLen int, allowNewlines bool, field string) (string, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	for _, r := range s {
		if r == '\n' && allowNewlines {
			continue
		}
		if unicode.IsControl(r) {
			return "", apperr.Validation("invalid_"+field, field+" contains invalid characters")
		}
	}
	if allowNewlines {
		for strings.Contains(s, "\n\n\n") {
			s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
		}
	}
	if utf8.RuneCountInString(s) > maxLen {
		return "", apperr.Validation(field+"_too_long", field+" is too long")
	}
	return s, nil
}
