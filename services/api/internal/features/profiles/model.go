package profiles

import "time"

var (
	Genders           = []string{"woman", "man", "nonbinary"}
	RelationshipGoals = []string{"long_term", "short_term", "friendship", "unsure"}
)

const (
	MinAge           = 18
	MaxAge           = 99
	MaxInterests     = 10
	MaxBioRunes      = 500
	MaxNameRunes     = 40
	MaxOccupationLen = 60
	MaxCityRunes     = 80
	MaxDistanceKm    = 500
)

type Interest struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type Privacy struct {
	Discoverable bool `json:"discoverable"`
	ShowDistance bool `json:"showDistance"`
}

// StoredProfile is the full row, including private fields.
type StoredProfile struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	Occupation       string
	RelationshipGoal string
	City             string
	Latitude         *float64
	Longitude        *float64
	Preferences      Preferences
	Privacy          Privacy
}

// OwnProfile is what the owner sees. It never contains raw coordinates.
type OwnProfile struct {
	UserID           string      `json:"userId"`
	FirstName        string      `json:"firstName"`
	Birthdate        string      `json:"birthdate"`
	Age              int         `json:"age"`
	Gender           string      `json:"gender"`
	Bio              string      `json:"bio"`
	Occupation       string      `json:"occupation"`
	RelationshipGoal string      `json:"relationshipGoal"`
	City             string      `json:"city"`
	HasLocation      bool        `json:"hasLocation"`
	Interests        []Interest  `json:"interests"`
	Photos           []Photo     `json:"photos"`
	Preferences      Preferences `json:"preferences"`
	Privacy          Privacy     `json:"privacy"`
	Complete         bool        `json:"complete"`
}

// Card is the public view of a profile shown to other users.
type Card struct {
	UserID           string     `json:"userId"`
	FirstName        string     `json:"firstName"`
	Age              int        `json:"age"`
	Gender           string     `json:"gender"`
	Bio              string     `json:"bio"`
	Occupation       string     `json:"occupation"`
	RelationshipGoal string     `json:"relationshipGoal"`
	City             string     `json:"city"`
	DistanceKm       *int       `json:"distanceKm"`
	Interests        []Interest `json:"interests"`
	SharedInterests  []string   `json:"sharedInterests"`
	Photos           []Photo    `json:"photos"`
}

// CardRow is the raw data a Card is built from.
type CardRow struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	Occupation       string
	RelationshipGoal string
	City             string
	DistanceKm       *float64
	ShowDistance     bool
}

type UpsertProfileRequest struct {
	FirstName        string   `json:"firstName"`
	Birthdate        string   `json:"birthdate"`
	Gender           string   `json:"gender"`
	Bio              string   `json:"bio"`
	Occupation       string   `json:"occupation"`
	RelationshipGoal string   `json:"relationshipGoal"`
	Interests        []string `json:"interests"`
	InterestedIn     []string `json:"interestedIn"`
}

type PreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type PrivacyRequest struct {
	Discoverable *bool `json:"discoverable"`
	ShowDistance *bool `json:"showDistance"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
	City      string   `json:"city"`
}
