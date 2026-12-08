package profiles

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	apperrors "example.com/api/internal/platform/errors"
)

func invalid(field, message string) error {
	return apperrors.BadRequest("invalid_"+field, message)
}

// Age returns the age in full years at `now`.
func Age(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

func normalizeText(s string) string {
	s = strings.TrimSpace(s)
	// Strip control characters except newlines (bio) to prevent layout abuse.
	return strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

func singleLine(s string) string {
	return strings.Join(strings.Fields(normalizeText(s)), " ")
}

// ValidateProfile checks and normalizes a full profile update.
func ValidateProfile(req UpdateProfileRequest, now time.Time) (ProfileUpdate, error) {
	var out ProfileUpdate

	out.FirstName = singleLine(req.FirstName)
	if n := utf8.RuneCountInString(out.FirstName); n < 1 || n > MaxNameRunes {
		return out, invalid("first_name", "first name must be 1 to 30 characters")
	}
	for _, r := range out.FirstName {
		if !unicode.IsLetter(r) && r != ' ' && r != '-' && r != '\'' && r != '’' && !unicode.Is(unicode.Mn, r) {
			return out, invalid("first_name", "first name may only contain letters, spaces, hyphens and apostrophes")
		}
	}

	birthdate, err := time.Parse(BirthdateLayout, strings.TrimSpace(req.Birthdate))
	if err != nil {
		return out, invalid("birthdate", "birthdate must use the YYYY-MM-DD format")
	}
	age := Age(birthdate, now)
	if age < MinAge {
		return out, apperrors.BadRequest("underage", "you must be at least 18 years old")
	}
	if age > MaxAge {
		return out, invalid("birthdate", "birthdate is not plausible")
	}
	out.Birthdate = birthdate

	out.Gender = strings.TrimSpace(req.Gender)
	if !slices.Contains(Genders, out.Gender) {
		return out, invalid("gender", "gender must be one of woman, man, nonbinary")
	}

	out.Bio = normalizeText(req.Bio)
	if utf8.RuneCountInString(out.Bio) > MaxBioRunes {
		return out, invalid("bio", "bio must be at most 500 characters")
	}
	if strings.Count(out.Bio, "\n") > 10 {
		return out, invalid("bio", "bio has too many line breaks")
	}

	out.JobTitle = singleLine(req.JobTitle)
	if utf8.RuneCountInString(out.JobTitle) > MaxJobRunes {
		return out, invalid("job_title", "job title must be at most 60 characters")
	}

	out.City = singleLine(req.City)
	if utf8.RuneCountInString(out.City) > MaxCityRunes {
		return out, invalid("city", "city must be at most 60 characters")
	}

	if req.HeightCm != nil {
		if *req.HeightCm < MinHeightCm || *req.HeightCm > MaxHeightCm {
			return out, invalid("height", "height must be between 120 and 230 cm")
		}
		h := *req.HeightCm
		out.HeightCm = &h
	}

	if req.RelationshipGoal != nil && *req.RelationshipGoal != "" {
		goal := strings.TrimSpace(*req.RelationshipGoal)
		if !slices.Contains(RelationshipGoals, goal) {
			return out, invalid("relationship_goal", "unknown relationship goal")
		}
		out.RelationshipGoal = &goal
	}

	return out, nil
}

func ValidatePreferences(req UpdatePreferencesRequest) (Preferences, error) {
	seen := map[string]bool{}
	interested := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		g = strings.TrimSpace(g)
		if !slices.Contains(Genders, g) {
			return Preferences{}, invalid("interested_in", "unknown gender in interestedIn")
		}
		if !seen[g] {
			seen[g] = true
			interested = append(interested, g)
		}
	}
	if len(interested) == 0 {
		return Preferences{}, invalid("interested_in", "select at least one gender")
	}
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, invalid("age_range", "age range must be within 18-99 and min <= max")
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, invalid("max_distance", "maximum distance must be between 1 and 500 km")
	}
	return Preferences{InterestedIn: interested, AgeMin: req.AgeMin, AgeMax: req.AgeMax, MaxDistanceKm: req.MaxDistanceKm}, nil
}

func ValidateInterestIDs(ids []int) ([]int, error) {
	if len(ids) > MaxInterests {
		return nil, invalid("interests", "select at most 10 interests")
	}
	seen := map[int]bool{}
	out := make([]int, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, invalid("interests", "unknown interest")
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

// MissingFields lists what prevents a profile from being discoverable.
func MissingFields(p StoredProfile) []string {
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
	if p.PhotoCount == 0 {
		missing = append(missing, "photos")
	}
	return missing
}
