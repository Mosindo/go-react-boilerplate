package profiles

import "time"

// Genders accepted by the product. Kept deliberately short and inclusive.
var Genders = []string{"woman", "man", "nonbinary"}

const (
	MinAge           = 18
	MaxAge           = 99
	MaxInterests     = 10
	MaxBioRunes      = 500
	MaxNameRunes     = 40
	MaxJobRunes      = 60
	MaxCityRunes     = 60
	MinDistanceKm    = 1
	MaxDistanceKm    = 500
	DefaultDistance  = 50
	birthdateLayout  = "2006-01-02"
	coordinateFactor = 100 // 2 decimals ≈ 1.1 km grid
)

type Interest struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

type Photo struct {
	ID         string `json:"id"`
	URL        string `json:"url"`
	Position   int    `json:"position"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	StorageKey string `json:"-"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type Privacy struct {
	IsVisible    bool `json:"isVisible"`
	ShowDistance bool `json:"showDistance"`
}

// OwnProfile is what the owner sees about themselves.
type OwnProfile struct {
	UserID      string      `json:"userId"`
	FirstName   string      `json:"firstName"`
	Birthdate   string      `json:"birthdate"`
	Age         int         `json:"age"`
	Gender      string      `json:"gender"`
	Bio         string      `json:"bio"`
	JobTitle    string      `json:"jobTitle"`
	City        string      `json:"city"`
	HasLocation bool        `json:"hasLocation"`
	Privacy     Privacy     `json:"privacy"`
	Preferences Preferences `json:"preferences"`
	Interests   []Interest  `json:"interests"`
	Photos      []Photo     `json:"photos"`
	IsComplete  bool        `json:"isComplete"`
	UpdatedAt   time.Time   `json:"updatedAt"`
}

// Card is the public view of someone else's profile. It never contains
// coordinates, email or birthdate — only an approximate distance.
type Card struct {
	UserID     string     `json:"userId"`
	FirstName  string     `json:"firstName"`
	Age        int        `json:"age"`
	Gender     string     `json:"gender"`
	Bio        string     `json:"bio"`
	JobTitle   string     `json:"jobTitle"`
	City       string     `json:"city"`
	DistanceKm *int       `json:"distanceKm"`
	Interests  []Interest `json:"interests"`
	Photos     []Photo    `json:"photos"`
	IsDemo     bool       `json:"isDemo"`
}

type UpsertProfileRequest struct {
	FirstName   string `json:"firstName" binding:"required,max=80"`
	Birthdate   string `json:"birthdate" binding:"required,len=10"`
	Gender      string `json:"gender" binding:"required,max=16"`
	Bio         string `json:"bio" binding:"max=2000"`
	JobTitle    string `json:"jobTitle" binding:"max=200"`
	City        string `json:"city" binding:"max=200"`
	InterestIDs []int  `json:"interestIds" binding:"max=10"`
}

type UpdatePreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,min=1,max=3"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type UpdatePrivacyRequest struct {
	IsVisible    *bool `json:"isVisible" binding:"required"`
	ShowDistance *bool `json:"showDistance" binding:"required"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

// ProfileInput is the validated, normalized form of UpsertProfileRequest.
type ProfileInput struct {
	FirstName   string
	Birthdate   time.Time
	Gender      string
	Bio         string
	JobTitle    string
	City        string
	InterestIDs []int
}

// StoredProfile is the raw database row of the owner's profile.
type StoredProfile struct {
	UserID       string
	FirstName    string
	Birthdate    time.Time
	Gender       string
	Bio          string
	JobTitle     string
	City         string
	HasLocation  bool
	IsVisible    bool
	ShowDistance bool
	UpdatedAt    time.Time
	Preferences  *Preferences
}

// StoredCard is the raw row behind a Card, with the viewer-relative distance.
type StoredCard struct {
	UserID       string
	FirstName    string
	Birthdate    time.Time
	Gender       string
	Bio          string
	JobTitle     string
	City         string
	ShowDistance bool
	IsDemo       bool
	DistanceKm   *float64
}
