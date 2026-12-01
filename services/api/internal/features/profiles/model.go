package profiles

import "time"

// Genders and relationship goals accepted by the API (mirrors DB checks).
var (
	Genders           = []string{"woman", "man", "nonbinary"}
	RelationshipGoals = []string{"long_term", "short_term", "friendship", "unsure"}
)

const (
	MinAge             = 18
	MaxAge             = 99
	MaxInterests       = 8
	MaxFirstNameRunes  = 40
	MaxBioRunes        = 500
	MaxOccupationRunes = 80
	MaxCityRunes       = 80
	MinDistanceKm      = 1
	MaxDistanceKm      = 500
)

type Interest struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type PhotoView struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Position int    `json:"position"`
}

// Card is the public, privacy-safe representation of a member shown to
// other members. It never contains e-mail, birthdate or coordinates.
type Card struct {
	UserID           string      `json:"userId"`
	FirstName        string      `json:"firstName"`
	Age              int         `json:"age"`
	Gender           string      `json:"gender"`
	Bio              string      `json:"bio"`
	Occupation       string      `json:"occupation"`
	RelationshipGoal string      `json:"relationshipGoal"`
	City             string      `json:"city"`
	DistanceKm       *int        `json:"distanceKm,omitempty"`
	Photos           []PhotoView `json:"photos"`
	Interests        []Interest  `json:"interests"`
}

type OwnProfile struct {
	FirstName        string      `json:"firstName"`
	Birthdate        string      `json:"birthdate"`
	Age              int         `json:"age"`
	Gender           string      `json:"gender"`
	Bio              string      `json:"bio"`
	Occupation       string      `json:"occupation"`
	RelationshipGoal string      `json:"relationshipGoal"`
	City             string      `json:"city"`
	HasLocation      bool        `json:"hasLocation"`
	Photos           []PhotoView `json:"photos"`
	Interests        []Interest  `json:"interests"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	MinAge        int      `json:"minAge"`
	MaxAge        int      `json:"maxAge"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
	Discoverable  bool     `json:"discoverable"`
	ShowDistance  bool     `json:"showDistance"`
}

type MyProfileResponse struct {
	Profile     *OwnProfile `json:"profile"`
	Preferences Preferences `json:"preferences"`
	Complete    bool        `json:"complete"`
}

type UpsertProfileRequest struct {
	FirstName        string   `json:"firstName" binding:"required,max=200"`
	Birthdate        string   `json:"birthdate" binding:"required,max=10"`
	Gender           string   `json:"gender" binding:"required,max=20"`
	Bio              string   `json:"bio" binding:"max=2000"`
	Occupation       string   `json:"occupation" binding:"max=400"`
	RelationshipGoal string   `json:"relationshipGoal" binding:"max=20"`
	City             string   `json:"city" binding:"max=400"`
	Interests        []string `json:"interests" binding:"max=20,dive,max=40"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type PreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,min=1,max=3,dive,max=20"`
	MinAge        int      `json:"minAge" binding:"required"`
	MaxAge        int      `json:"maxAge" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
	Discoverable  *bool    `json:"discoverable" binding:"required"`
	ShowDistance  *bool    `json:"showDistance" binding:"required"`
}

// ProfileInput is a validated, normalised profile.
type ProfileInput struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	Occupation       string
	RelationshipGoal string
	City             string
	Interests        []string
}

type storedProfile struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	Occupation       string
	RelationshipGoal string
	City             string
	HasLocation      bool
}

type storedCard struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	Occupation       string
	RelationshipGoal string
	City             string
	DistanceKm       *float64
}

type storedPhoto struct {
	ID       string
	UserID   string
	Width    int
	Height   int
	Position int
}
