package profiles

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/apperr"
)

const (
	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxDistanceKm   = 500
	maxFirstName    = 40
	maxBio          = 500
	maxJobTitle     = 60
	maxCity         = 80
	birthdateLayout = "2006-01-02"
)

// Age returns the number of full years between birth and now.
func Age(birth, now time.Time) int {
	years := now.Year() - birth.Year()
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < birth.Day()) {
		years--
	}
	return years
}

// BirthdateBounds returns the inclusive range of birthdates matching an age
// range at the given date: [oldest, youngest].
func BirthdateBounds(ageMin, ageMax int, now time.Time) (oldest, youngest time.Time) {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	youngest = today.AddDate(-ageMin, 0, 0)
	oldest = today.AddDate(-(ageMax + 1), 0, 1)
	return oldest, youngest
}

// RoundCoordinate keeps two decimals (~1.1 km) so the exact position of a
// member is never stored.
func RoundCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

// ApproxDistance converts a raw distance to the coarse value shown to users.
func ApproxDistance(km float64) int {
	if km < 1 {
		return 1
	}
	if km < 10 {
		return int(math.Round(km))
	}
	return int(math.Round(km/5) * 5)
}

func IsGender(v string) bool {
	for _, g := range Genders {
		if g == v {
			return true
		}
	}
	return false
}

func invalid(code, msg string) error { return apperr.Invalid(code, msg) }

// cleanText trims, collapses runs of spaces and rejects control characters
// (newlines are allowed only when multiline is true).
func cleanText(v string, multiline bool) (string, bool) {
	v = strings.TrimSpace(v)
	var b strings.Builder
	for _, r := range v {
		if r == '\n' && multiline {
			b.WriteRune(r)
			continue
		}
		if r == '\r' && multiline {
			continue
		}
		if unicode.IsControl(r) {
			return "", false
		}
		b.WriteRune(r)
	}
	return b.String(), true
}

func validName(v string) bool {
	if v == "" || utf8.RuneCountInString(v) > maxFirstName {
		return false
	}
	for _, r := range v {
		if !(unicode.IsLetter(r) || r == ' ' || r == '-' || r == '\'' || r == '’' || r == '.') {
			return false
		}
	}
	return true
}

type validatedProfile struct {
	FirstName   string
	Birthdate   time.Time
	Gender      string
	Bio         string
	JobTitle    string
	City        string
	InterestIDs []int
	Preferences Preferences
	Settings    Settings
}

// ValidateUpsert normalises and validates a profile write. All business rules
// are enforced here, independently of the client.
func ValidateUpsert(req UpsertProfileRequest, now time.Time) (validatedProfile, error) {
	var out validatedProfile

	name, ok := cleanText(req.FirstName, false)
	if !ok || !validName(name) {
		return out, invalid("invalid_first_name", "first name must be 1-40 letters")
	}
	out.FirstName = name

	birth, err := time.Parse(birthdateLayout, strings.TrimSpace(req.Birthdate))
	if err != nil {
		return out, invalid("invalid_birthdate", "birthdate must use the YYYY-MM-DD format")
	}
	age := Age(birth, now)
	if birth.After(now) || age < MinAge {
		return out, invalid("underage", "you must be at least 18 years old")
	}
	if age > MaxAge {
		return out, invalid("invalid_birthdate", "please enter a valid birthdate")
	}
	out.Birthdate = birth

	if !IsGender(req.Gender) {
		return out, invalid("invalid_gender", "gender must be woman, man or nonbinary")
	}
	out.Gender = req.Gender

	bio, ok := cleanText(req.Bio, true)
	if !ok || utf8.RuneCountInString(bio) > maxBio {
		return out, invalid("invalid_bio", "bio must be at most 500 characters")
	}
	out.Bio = bio

	job, ok := cleanText(req.JobTitle, false)
	if !ok || utf8.RuneCountInString(job) > maxJobTitle {
		return out, invalid("invalid_job_title", "job title must be at most 60 characters")
	}
	out.JobTitle = job

	city, ok := cleanText(req.City, false)
	if !ok || utf8.RuneCountInString(city) > maxCity {
		return out, invalid("invalid_city", "city must be at most 80 characters")
	}
	out.City = city

	seen := map[int]bool{}
	for _, id := range req.InterestIDs {
		if id <= 0 {
			return out, invalid("invalid_interests", "unknown interest")
		}
		if !seen[id] {
			seen[id] = true
			out.InterestIDs = append(out.InterestIDs, id)
		}
	}
	if len(out.InterestIDs) > MaxInterests {
		return out, invalid("too_many_interests", "choose at most 10 interests")
	}

	prefs, err := ValidatePreferences(req.Preferences)
	if err != nil {
		return out, err
	}
	out.Preferences = prefs

	out.Settings = Settings{Discoverable: true, ShowDistance: true}
	if req.Settings != nil {
		out.Settings = *req.Settings
	}
	return out, nil
}

func ValidatePreferences(p Preferences) (Preferences, error) {
	seen := map[string]bool{}
	interested := make([]string, 0, len(p.InterestedIn))
	for _, g := range p.InterestedIn {
		if !IsGender(g) {
			return Preferences{}, invalid("invalid_preferences", "interestedIn contains an unknown gender")
		}
		if !seen[g] {
			seen[g] = true
			interested = append(interested, g)
		}
	}
	if len(interested) == 0 {
		return Preferences{}, invalid("invalid_preferences", "choose at least one gender you are interested in")
	}
	if p.AgeMin < MinAge || p.AgeMax > MaxAge || p.AgeMin > p.AgeMax {
		return Preferences{}, invalid("invalid_preferences", "age range must be within 18-99")
	}
	if p.MaxDistanceKm < 1 || p.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, invalid("invalid_preferences", "distance must be between 1 and 500 km")
	}
	return Preferences{InterestedIn: interested, AgeMin: p.AgeMin, AgeMax: p.AgeMax, MaxDistanceKm: p.MaxDistanceKm}, nil
}

func ValidateLocation(lat, lng float64) error {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return invalid("invalid_location", "invalid coordinates")
	}
	return nil
}
