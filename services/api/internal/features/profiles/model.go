package profiles

import (
	"time"

	"example.com/api/internal/features/photos"
)

var (
	Genders           = []string{"woman", "man", "nonbinary"}
	RelationshipGoals = []string{"long_term", "short_term", "friendship", "unsure"}
)

const (
	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxBioRunes     = 500
	MaxNameRunes    = 40
	MaxJobRunes     = 60
	MaxSchoolRunes  = 80
	MaxCityRunes    = 60
	DefaultDistance = 50
)

type Profile struct {
	UserID            string
	FirstName         string
	Birthdate         time.Time
	Gender            string
	Bio               string
	JobTitle          string
	Education         string
	City              string
	HeightCm          *int
	RelationshipGoal  *string
	HasLocation       bool
	LocationUpdatedAt *time.Time
	Discoverable      bool
	ShowDistance      bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type Preferences struct {
	InterestedIn  []string
	AgeMin        int
	AgeMax        int
	MaxDistanceKm int
}

type Interest struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

// ProfileInput is the validated payload for creating / editing a profile.
type ProfileInput struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	Education        string
	City             string
	HeightCm         *int
	RelationshipGoal *string
	InterestIDs      []int
}

// Card is the public view of someone else's profile. It never contains
// email, birthdate or coordinates; distance is rounded to whole kilometres.
type Card struct {
	UserID           string        `json:"userId"`
	FirstName        string        `json:"firstName"`
	Age              int           `json:"age"`
	Gender           string        `json:"gender"`
	Bio              string        `json:"bio"`
	JobTitle         string        `json:"jobTitle"`
	Education        string        `json:"education"`
	City             string        `json:"city"`
	HeightCm         *int          `json:"heightCm"`
	RelationshipGoal *string       `json:"relationshipGoal"`
	Interests        []Interest    `json:"interests"`
	SharedInterests  int           `json:"sharedInterests"`
	Photos           []photos.View `json:"photos"`
	DistanceKm       *int          `json:"distanceKm"`
	IsDemo           bool          `json:"isDemo"`
}

// --- HTTP payloads ---

type UpsertProfileRequest struct {
	FirstName        string  `json:"firstName" binding:"required,max=200"`
	Birthdate        string  `json:"birthdate" binding:"required,datetime=2006-01-02"`
	Gender           string  `json:"gender" binding:"required,oneof=woman man nonbinary"`
	Bio              string  `json:"bio" binding:"max=4000"`
	JobTitle         string  `json:"jobTitle" binding:"max=400"`
	Education        string  `json:"education" binding:"max=400"`
	City             string  `json:"city" binding:"max=400"`
	HeightCm         *int    `json:"heightCm" binding:"omitempty,min=120,max=230"`
	RelationshipGoal *string `json:"relationshipGoal" binding:"omitempty,oneof=long_term short_term friendship unsure"`
	InterestIDs      []int   `json:"interestIds" binding:"max=10,unique,dive,min=1,max=32767"`
}

type PreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,min=1,max=3,unique,dive,oneof=woman man nonbinary"`
	AgeMin        int      `json:"ageMin" binding:"required,min=18,max=99"`
	AgeMax        int      `json:"ageMax" binding:"required,min=18,max=99,gtefield=AgeMin"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required,min=1,max=500"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required,min=-90,max=90"`
	Longitude *float64 `json:"longitude" binding:"required,min=-180,max=180"`
}

type PrivacyRequest struct {
	Discoverable *bool `json:"discoverable"`
	ShowDistance *bool `json:"showDistance"`
}

type ProfileView struct {
	FirstName         string     `json:"firstName"`
	Birthdate         string     `json:"birthdate"`
	Age               int        `json:"age"`
	Gender            string     `json:"gender"`
	Bio               string     `json:"bio"`
	JobTitle          string     `json:"jobTitle"`
	Education         string     `json:"education"`
	City              string     `json:"city"`
	HeightCm          *int       `json:"heightCm"`
	RelationshipGoal  *string    `json:"relationshipGoal"`
	Interests         []Interest `json:"interests"`
	HasLocation       bool       `json:"hasLocation"`
	LocationUpdatedAt *time.Time `json:"locationUpdatedAt"`
	Discoverable      bool       `json:"discoverable"`
	ShowDistance      bool       `json:"showDistance"`
}

type PreferencesView struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type Completion struct {
	HasProfile     bool `json:"hasProfile"`
	HasPreferences bool `json:"hasPreferences"`
	HasPhoto       bool `json:"hasPhoto"`
	HasLocation    bool `json:"hasLocation"`
	IsComplete     bool `json:"isComplete"`
}

type MyProfileResponse struct {
	Profile     *ProfileView     `json:"profile"`
	Preferences *PreferencesView `json:"preferences"`
	Photos      []photos.View    `json:"photos"`
	Completion  Completion       `json:"completion"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}
