package profiles

import (
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"example.com/api/internal/platform/apperr"
)

var (
	ErrInvalidName         = apperr.BadRequest("invalid_first_name", "Le prénom doit contenir entre 1 et 40 lettres.")
	ErrInvalidBirthdate    = apperr.BadRequest("invalid_birthdate", "Date de naissance invalide (format AAAA-MM-JJ).")
	ErrUnderage            = apperr.BadRequest("underage", "Lueur est réservé aux personnes majeures (18 ans et plus).")
	ErrInvalidGender       = apperr.BadRequest("invalid_gender", "Genre invalide.")
	ErrBioTooLong          = apperr.BadRequest("bio_too_long", "La bio ne peut pas dépasser 500 caractères.")
	ErrCityTooLong         = apperr.BadRequest("city_too_long", "La ville ne peut pas dépasser 80 caractères.")
	ErrTooManyInterests    = apperr.BadRequest("too_many_interests", "Choisissez au maximum 10 centres d'intérêt.")
	ErrUnknownInterest     = apperr.BadRequest("unknown_interest", "Centre d'intérêt inconnu.")
	ErrInvalidInterestedIn = apperr.BadRequest("invalid_interested_in", "Choisissez au moins un genre recherché.")
	ErrInvalidAgeRange     = apperr.BadRequest("invalid_age_range", "Tranche d'âge invalide (18 à 99 ans).")
	ErrInvalidDistance     = apperr.BadRequest("invalid_distance", "La distance doit être comprise entre 1 et 500 km.")
	ErrInvalidLocation     = apperr.BadRequest("invalid_location", "Coordonnées invalides.")
)

var validGenders = map[string]bool{GenderWoman: true, GenderMan: true, GenderNonbinary: true}

// ValidateProfile normalizes and checks a profile update. Interest ids are checked for
// existence by the caller against the catalog.
func ValidateProfile(req UpdateProfileRequest, today time.Time) (ProfileInput, error) {
	name := collapseSpaces(req.FirstName)
	if n := len([]rune(name)); n < 1 || n > MaxNameRunes {
		return ProfileInput{}, ErrInvalidName
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || r == ' ' || r == '-' || r == '\'' || r == '’' || unicode.Is(unicode.Mn, r)) {
			return ProfileInput{}, ErrInvalidName
		}
	}

	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(req.Birthdate))
	if err != nil {
		return ProfileInput{}, ErrInvalidBirthdate
	}
	age := AgeOn(birthdate, today)
	if age < MinAge {
		return ProfileInput{}, ErrUnderage
	}
	if age > 120 {
		return ProfileInput{}, ErrInvalidBirthdate
	}

	gender := strings.TrimSpace(req.Gender)
	if !validGenders[gender] {
		return ProfileInput{}, ErrInvalidGender
	}

	bio := cleanMultiline(req.Bio)
	if len([]rune(bio)) > MaxBioRunes {
		return ProfileInput{}, ErrBioTooLong
	}
	city := collapseSpaces(req.City)
	if len([]rune(city)) > MaxCityRunes {
		return ProfileInput{}, ErrCityTooLong
	}

	ids := uniqueInts(req.InterestIDs)
	if len(ids) > MaxInterests {
		return ProfileInput{}, ErrTooManyInterests
	}
	for _, id := range ids {
		if id <= 0 || id > math.MaxInt16 {
			return ProfileInput{}, ErrUnknownInterest
		}
	}

	return ProfileInput{FirstName: name, Birthdate: birthdate, Gender: gender, Bio: bio, City: city, InterestIDs: ids}, nil
}

func ValidatePreferences(req UpdatePreferencesRequest) (Preferences, error) {
	seen := map[string]bool{}
	genders := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		g = strings.TrimSpace(g)
		if !validGenders[g] {
			return Preferences{}, ErrInvalidInterestedIn
		}
		if !seen[g] {
			seen[g] = true
			genders = append(genders, g)
		}
	}
	if len(genders) == 0 {
		return Preferences{}, ErrInvalidInterestedIn
	}
	sort.Strings(genders)
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, ErrInvalidAgeRange
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, ErrInvalidDistance
	}
	return Preferences{InterestedIn: genders, AgeMin: req.AgeMin, AgeMax: req.AgeMax, MaxDistanceKm: req.MaxDistanceKm}, nil
}

// RoundCoordinates snaps a position to a ~1 km grid (2 decimals). Only the rounded value
// is ever stored, so the exact position of a member cannot leak from the database.
func RoundCoordinates(lat, lng float64) (float64, float64, error) {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return 0, 0, ErrInvalidLocation
	}
	return math.Round(lat*100) / 100, math.Round(lng*100) / 100, nil
}

// DisplayDistance converts a raw distance into the coarse value shown to users: "under
// 5 km", then steps of 5 km up to 50 km and of 10 km beyond. Coarse steps on top of the
// ~1 km location grid make trilateration of a member's position impractical.
func DisplayDistance(km float64) int {
	switch {
	case km <= 5:
		return 5
	case km <= 50:
		return int(math.Ceil(km/5) * 5)
	default:
		return int(math.Ceil(km/10) * 10)
	}
}

// AgeOn returns the age in completed years at the given day.
func AgeOn(birthdate, day time.Time) int {
	years := day.Year() - birthdate.Year()
	if day.Month() < birthdate.Month() || (day.Month() == birthdate.Month() && day.Day() < birthdate.Day()) {
		years--
	}
	return years
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// cleanMultiline trims, drops control characters and limits consecutive blank lines.
func cleanMultiline(s string) string {
	var b strings.Builder
	newlines := 0
	for _, r := range strings.TrimSpace(s) {
		if r == '\r' {
			continue
		}
		if r == '\n' {
			newlines++
			if newlines > 2 {
				continue
			}
			b.WriteRune(r)
			continue
		}
		if unicode.IsControl(r) {
			continue
		}
		newlines = 0
		b.WriteRune(r)
	}
	return b.String()
}

func uniqueInts(values []int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
