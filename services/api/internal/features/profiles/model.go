package profiles

import "time"

const (
	GenderWoman     = "woman"
	GenderMan       = "man"
	GenderNonbinary = "nonbinary"

	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxPhotos       = 6
	MaxBioRunes     = 500
	MaxNameRunes    = 30
	MaxJobRunes     = 60
	MaxCityRunes    = 60
	MaxDistanceKm   = 500
	MinHeightCm     = 120
	MaxHeightCm     = 230
	BirthdateLayout = "2006-01-02"
)

var (
	Genders           = []string{GenderWoman, GenderMan, GenderNonbinary}
	RelationshipGoals = []string{"long_term", "short_term", "friendship", "undecided"}
)

type Interest struct {
	ID    int    `json:"id"`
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

// StoredProfile is the raw database row of a profile.
type StoredProfile struct {
	UserID           string
	FirstName        string
	Birthdate        *time.Time
	Gender           *string
	Bio              string
	JobTitle         string
	HeightCm         *int
	RelationshipGoal *string
	City             string
	Lat              *float64
	Lng              *float64
	IsVisible        bool
	ShowDistance     bool
	PhotoCount       int
}

// MyProfile is what the owner sees: everything, including privacy settings.
type MyProfile struct {
	UserID           string      `json:"userId"`
	FirstName        string      `json:"firstName"`
	Birthdate        *string     `json:"birthdate"`
	Age              *int        `json:"age"`
	Gender           *string     `json:"gender"`
	Bio              string      `json:"bio"`
	JobTitle         string      `json:"jobTitle"`
	HeightCm         *int        `json:"heightCm"`
	RelationshipGoal *string     `json:"relationshipGoal"`
	City             string      `json:"city"`
	HasLocation      bool        `json:"hasLocation"`
	IsVisible        bool        `json:"isVisible"`
	ShowDistance     bool        `json:"showDistance"`
	Interests        []Interest  `json:"interests"`
	Photos           []Photo     `json:"photos"`
	Preferences      Preferences `json:"preferences"`
	IsComplete       bool        `json:"isComplete"`
	Missing          []string    `json:"missing"`
}

// Card is the public view of a profile shown to other users. It never contains
// e-mail, birthdate or coordinates.
type Card struct {
	UserID           string     `json:"userId"`
	FirstName        string     `json:"firstName"`
	Age              int        `json:"age"`
	Gender           string     `json:"gender"`
	Bio              string     `json:"bio"`
	JobTitle         string     `json:"jobTitle"`
	HeightCm         *int       `json:"heightCm"`
	RelationshipGoal *string    `json:"relationshipGoal"`
	City             string     `json:"city"`
	DistanceKm       *int       `json:"distanceKm"`
	Interests        []Interest `json:"interests"`
	SharedInterests  []int      `json:"sharedInterestIds"`
	Photos           []Photo    `json:"photos"`
}

type UpdateProfileRequest struct {
	FirstName        string  `json:"firstName"`
	Birthdate        string  `json:"birthdate"`
	Gender           string  `json:"gender"`
	Bio              string  `json:"bio"`
	JobTitle         string  `json:"jobTitle"`
	HeightCm         *int    `json:"heightCm"`
	RelationshipGoal *string `json:"relationshipGoal"`
	City             string  `json:"city"`
}

type UpdatePreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type UpdateInterestsRequest struct {
	InterestIDs []int `json:"interestIds"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type UpdatePrivacyRequest struct {
	IsVisible    *bool `json:"isVisible" binding:"required"`
	ShowDistance *bool `json:"showDistance" binding:"required"`
}

// ProfileUpdate is the validated, normalized form of UpdateProfileRequest.
type ProfileUpdate struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	HeightCm         *int
	RelationshipGoal *string
	City             string
}

// Summary is the compact identity shown in lists (matches, blocks, events).
type Summary struct {
	UserID    string  `json:"userId"`
	FirstName string  `json:"firstName"`
	Age       *int    `json:"age"`
	PhotoURL  *string `json:"photoUrl"`
}
