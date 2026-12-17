package profiles

import "time"

const (
	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxBioRunes     = 500
	MaxNameRunes    = 40
	MaxJobRunes     = 80
	MaxCityRunes    = 80
	MinHeightCm     = 120
	MaxHeightCm     = 230
	MaxDistanceKm   = 500
	DateLayout      = "2006-01-02"
	locationGridDeg = 0.01 // ~1.1 km: stored coordinates are snapped to this grid.
)

var (
	Genders           = []string{"woman", "man", "nonbinary"}
	RelationshipGoals = []string{"long_term", "short_term", "friendship", "unsure"}
)

type Interest struct {
	Slug     string `json:"slug"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Position int    `json:"position"`
}

// PublicProfile is what another member is allowed to see. It never contains
// coordinates, email, birthdate or moderation state.
type PublicProfile struct {
	ID               string     `json:"id"`
	FirstName        string     `json:"firstName"`
	Age              int        `json:"age"`
	Gender           string     `json:"gender"`
	Bio              string     `json:"bio"`
	JobTitle         string     `json:"jobTitle"`
	HeightCm         *int       `json:"heightCm"`
	RelationshipGoal string     `json:"relationshipGoal"`
	City             string     `json:"city"`
	DistanceKm       *int       `json:"distanceKm"`
	Photos           []Photo    `json:"photos"`
	Interests        []Interest `json:"interests"`
	IsDemo           bool       `json:"isDemo"`
}

// Summary is the compact representation used in match and chat lists.
type Summary struct {
	ID        string  `json:"id"`
	FirstName string  `json:"firstName"`
	Age       int     `json:"age"`
	Photo     *Photo  `json:"photo"`
	IsDemo    bool    `json:"isDemo"`
	City      string  `json:"city"`
	Distance  *string `json:"-"`
}

type OwnProfile struct {
	FirstName        string     `json:"firstName"`
	Birthdate        string     `json:"birthdate"`
	Age              int        `json:"age"`
	Gender           string     `json:"gender"`
	Bio              string     `json:"bio"`
	JobTitle         string     `json:"jobTitle"`
	HeightCm         *int       `json:"heightCm"`
	RelationshipGoal string     `json:"relationshipGoal"`
	City             string     `json:"city"`
	HasLocation      bool       `json:"hasLocation"`
	Discoverable     bool       `json:"discoverable"`
	ShowDistance     bool       `json:"showDistance"`
	Interests        []Interest `json:"interests"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type Completion struct {
	HasProfile     bool `json:"hasProfile"`
	HasPhoto       bool `json:"hasPhoto"`
	HasLocation    bool `json:"hasLocation"`
	HasPreferences bool `json:"hasPreferences"`
	IsComplete     bool `json:"isComplete"`
}

type MeResponse struct {
	Profile     *OwnProfile  `json:"profile"`
	Preferences *Preferences `json:"preferences"`
	Photos      []Photo      `json:"photos"`
	Completion  Completion   `json:"completion"`
	IsDemo      bool         `json:"isDemo"`
}

type UpdateProfileRequest struct {
	FirstName        string   `json:"firstName" binding:"required,max=120"`
	Birthdate        string   `json:"birthdate" binding:"required,len=10"`
	Gender           string   `json:"gender" binding:"required,max=20"`
	Bio              string   `json:"bio" binding:"max=2000"`
	JobTitle         string   `json:"jobTitle" binding:"max=320"`
	HeightCm         *int     `json:"heightCm"`
	RelationshipGoal string   `json:"relationshipGoal" binding:"max=20"`
	City             string   `json:"city" binding:"max=320"`
	Interests        []string `json:"interests" binding:"max=10,dive,max=40"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      *string  `json:"city" binding:"omitempty,max=320"`
}

type UpdatePreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,min=1,max=3,dive,max=20"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type UpdatePrivacyRequest struct {
	Discoverable *bool `json:"discoverable"`
	ShowDistance *bool `json:"showDistance"`
}

// ProfileInput is the validated, normalized form of UpdateProfileRequest.
type ProfileInput struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	HeightCm         *int
	RelationshipGoal string
	City             string
	InterestSlugs    []string
}
