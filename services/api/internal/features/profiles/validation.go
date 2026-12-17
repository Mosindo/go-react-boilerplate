package profiles

import (
	"math"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/httpx"
)

func invalid(message string) error {
	return httpx.NewError(http.StatusBadRequest, "validation_error", message)
}

// AgeOn returns the age in full years at the given moment.
func AgeOn(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// cleanText trims, collapses internal whitespace runs on single-line fields
// and strips control characters.
func cleanText(value string, singleLine bool) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(value) {
		if r == '\n' && !singleLine {
			b.WriteRune(r)
			continue
		}
		if unicode.IsControl(r) {
			if singleLine || r == '\t' || r == '\r' {
				b.WriteRune(' ')
			}
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if singleLine {
		out = strings.Join(strings.Fields(out), " ")
	}
	return strings.TrimSpace(out)
}

func ValidateProfile(req UpdateProfileRequest, now time.Time) (ProfileInput, error) {
	in := ProfileInput{
		FirstName:        cleanText(req.FirstName, true),
		Gender:           strings.TrimSpace(req.Gender),
		Bio:              cleanText(req.Bio, false),
		JobTitle:         cleanText(req.JobTitle, true),
		HeightCm:         req.HeightCm,
		RelationshipGoal: strings.TrimSpace(req.RelationshipGoal),
		City:             cleanText(req.City, true),
	}

	if n := utf8.RuneCountInString(in.FirstName); n < 1 || n > MaxNameRunes {
		return ProfileInput{}, invalid("first name must be between 1 and 40 characters")
	}
	for _, r := range in.FirstName {
		if !(unicode.IsLetter(r) || r == ' ' || r == '-' || r == '\'' || r == '’' || unicode.Is(unicode.Mn, r)) {
			return ProfileInput{}, invalid("first name may only contain letters, spaces, hyphens and apostrophes")
		}
	}

	birthdate, err := time.Parse(DateLayout, strings.TrimSpace(req.Birthdate))
	if err != nil {
		return ProfileInput{}, invalid("birthdate must use the YYYY-MM-DD format")
	}
	age := AgeOn(birthdate, now)
	if age < MinAge {
		return ProfileInput{}, httpx.NewError(http.StatusUnprocessableEntity, "underage", "you must be at least 18 years old to use the app")
	}
	if age > MaxAge {
		return ProfileInput{}, invalid("birthdate is not plausible")
	}
	in.Birthdate = birthdate

	if !slices.Contains(Genders, in.Gender) {
		return ProfileInput{}, invalid("gender must be one of woman, man, nonbinary")
	}
	if in.RelationshipGoal == "" {
		in.RelationshipGoal = "unsure"
	}
	if !slices.Contains(RelationshipGoals, in.RelationshipGoal) {
		return ProfileInput{}, invalid("relationship goal is not valid")
	}
	if utf8.RuneCountInString(in.Bio) > MaxBioRunes {
		return ProfileInput{}, invalid("bio must be at most 500 characters")
	}
	if utf8.RuneCountInString(in.JobTitle) > MaxJobRunes {
		return ProfileInput{}, invalid("job title must be at most 80 characters")
	}
	if utf8.RuneCountInString(in.City) > MaxCityRunes {
		return ProfileInput{}, invalid("city must be at most 80 characters")
	}
	if in.HeightCm != nil && (*in.HeightCm < MinHeightCm || *in.HeightCm > MaxHeightCm) {
		return ProfileInput{}, invalid("height must be between 120 and 230 cm")
	}

	seen := map[string]bool{}
	for _, slug := range req.Interests {
		s := strings.ToLower(strings.TrimSpace(slug))
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		in.InterestSlugs = append(in.InterestSlugs, s)
	}
	if len(in.InterestSlugs) > MaxInterests {
		return ProfileInput{}, invalid("at most 10 interests can be selected")
	}
	return in, nil
}

func ValidatePreferences(req UpdatePreferencesRequest) (Preferences, error) {
	seen := map[string]bool{}
	var genders []string
	for _, g := range req.InterestedIn {
		g = strings.TrimSpace(g)
		if !slices.Contains(Genders, g) {
			return Preferences{}, invalid("interestedIn contains an unknown value")
		}
		if !seen[g] {
			seen[g] = true
			genders = append(genders, g)
		}
	}
	if len(genders) == 0 {
		return Preferences{}, invalid("select at least one gender")
	}
	slices.Sort(genders)
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, invalid("age range must be within 18-99 and min <= max")
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, invalid("distance must be between 1 and 500 km")
	}
	return Preferences{InterestedIn: genders, AgeMin: req.AgeMin, AgeMax: req.AgeMax, MaxDistanceKm: req.MaxDistanceKm}, nil
}

// CoarsenCoordinates validates and snaps coordinates to a ~1 km grid so the
// exact position of a member is never stored.
func CoarsenCoordinates(lat, lng float64) (float64, float64, error) {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return 0, 0, invalid("coordinates are out of range")
	}
	snap := func(v float64) float64 {
		return math.Round(v/locationGridDeg) * locationGridDeg
	}
	return math.Round(snap(lat)*100) / 100, math.Round(snap(lng)*100) / 100, nil
}

// ApproximateDistanceKm rounds a distance for display. Very short distances
// are floored to 1 km to avoid revealing precise proximity.
func ApproximateDistanceKm(km float64) int {
	if km < 1.5 {
		return 1
	}
	if km < 10 {
		return int(math.Round(km))
	}
	return int(math.Round(km/5) * 5)
}
