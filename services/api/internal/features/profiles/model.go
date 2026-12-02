package profiles

import "time"

const (
	GenderWoman     = "woman"
	GenderMan       = "man"
	GenderNonbinary = "nonbinary"

	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxBioRunes     = 500
	MaxCityRunes    = 80
	MaxNameRunes    = 40
	MaxDistanceKm   = 500
	DefaultDistance = 50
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

// PublicProfile is what other members may see. It never contains the e-mail, birthdate
// or coordinates: only an age and an approximate, rounded distance.
type PublicProfile struct {
	UserID         string     `json:"userId"`
	FirstName      string     `json:"firstName"`
	Age            int        `json:"age"`
	Gender         string     `json:"gender"`
	Bio            string     `json:"bio"`
	City           string     `json:"city"`
	DistanceKm     *int       `json:"distanceKm"`
	RecentlyActive bool       `json:"recentlyActive"`
	IsDemo         bool       `json:"isDemo"`
	Interests      []Interest `json:"interests"`
	Photos         []Photo    `json:"photos"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type MyProfile struct {
	UserID       string       `json:"userId"`
	FirstName    string       `json:"firstName"`
	Birthdate    string       `json:"birthdate"`
	Age          int          `json:"age"`
	Gender       string       `json:"gender"`
	Bio          string       `json:"bio"`
	City         string       `json:"city"`
	HasLocation  bool         `json:"hasLocation"`
	IsVisible    bool         `json:"isVisible"`
	ShowDistance bool         `json:"showDistance"`
	Interests    []Interest   `json:"interests"`
	Photos       []Photo      `json:"photos"`
	Preferences  *Preferences `json:"preferences"`
}

type UpdateProfileRequest struct {
	FirstName   string `json:"firstName" binding:"required,max=80"`
	Birthdate   string `json:"birthdate" binding:"required,max=10"`
	Gender      string `json:"gender" binding:"required,max=16"`
	Bio         string `json:"bio" binding:"max=2000"`
	City        string `json:"city" binding:"max=200"`
	InterestIDs []int  `json:"interestIds" binding:"max=20"`
}

type UpdatePreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type UpdatePrivacyRequest struct {
	IsVisible    *bool `json:"isVisible"`
	ShowDistance *bool `json:"showDistance"`
}

// ProfileInput is a validated, normalized profile update.
type ProfileInput struct {
	FirstName   string
	Birthdate   time.Time
	Gender      string
	Bio         string
	City        string
	InterestIDs []int
}
