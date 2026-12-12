package profiles

import (
	"time"

	"example.com/api/internal/features/photos"
)

const (
	MinAge           = 18
	MaxAge           = 100
	MaxInterests     = 10
	MaxFirstNameLen  = 40
	MaxBioLen        = 500
	MaxCityLen       = 80
	MaxDistanceKm    = 500
	DefaultDistance  = 50
	defaultAgeWindow = 8
)

var Genders = []string{"woman", "man", "nonbinary"}

type Interest struct {
	ID    int    `json:"id"`
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	MinAge        int      `json:"minAge"`
	MaxAge        int      `json:"maxAge"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type Privacy struct {
	IsVisible    bool `json:"isVisible"`
	ShowDistance bool `json:"showDistance"`
}

type MyProfile struct {
	UserID      string         `json:"userId"`
	FirstName   string         `json:"firstName"`
	Birthdate   string         `json:"birthdate"`
	Age         int            `json:"age"`
	Gender      string         `json:"gender"`
	Bio         string         `json:"bio"`
	City        string         `json:"city"`
	HasLocation bool           `json:"hasLocation"`
	Interests   []Interest     `json:"interests"`
	Photos      []photos.Photo `json:"photos"`
	Preferences Preferences    `json:"preferences"`
	Privacy     Privacy        `json:"privacy"`
	Completed   bool           `json:"completed"`
}

type PublicProfile struct {
	UserID            string         `json:"userId"`
	FirstName         string         `json:"firstName"`
	Age               int            `json:"age"`
	Gender            string         `json:"gender"`
	Bio               string         `json:"bio"`
	City              string         `json:"city"`
	DistanceKm        *int           `json:"distanceKm"`
	Interests         []Interest     `json:"interests"`
	SharedInterestIDs []int          `json:"sharedInterestIds"`
	Photos            []photos.Photo `json:"photos"`
	IsDemo            bool           `json:"isDemo"`
}

// StoredProfile is the database row of a profile joined with its preferences.
type StoredProfile struct {
	UserID       string
	FirstName    string
	Birthdate    time.Time
	Gender       string
	Bio          string
	City         string
	Latitude     *float64
	Longitude    *float64
	IsVisible    bool
	ShowDistance bool
	IsDemo       bool
	Preferences  Preferences
}

type UpsertProfileRequest struct {
	FirstName   string `json:"firstName" binding:"required"`
	Birthdate   string `json:"birthdate" binding:"required"`
	Gender      string `json:"gender" binding:"required"`
	Bio         string `json:"bio"`
	City        string `json:"city"`
	InterestIDs []int  `json:"interestIds"`
}

type PreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required"`
	MinAge        int      `json:"minAge" binding:"required"`
	MaxAge        int      `json:"maxAge" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type PrivacyRequest struct {
	IsVisible    *bool `json:"isVisible" binding:"required"`
	ShowDistance *bool `json:"showDistance" binding:"required"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}
