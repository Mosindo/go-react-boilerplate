package profiles

import "time"

const (
	GenderWoman     = "woman"
	GenderMan       = "man"
	GenderNonBinary = "nonbinary"

	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxBioRunes     = 500
	MaxNameRunes    = 40
	MaxJobRunes     = 80
	MaxCityRunes    = 80
	MinDistanceKm   = 1
	MaxDistanceKm   = 500
	DefaultDistance = 50
)

var AllGenders = []string{GenderWoman, GenderMan, GenderNonBinary}

type Interest struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	MinAge        int      `json:"minAge"`
	MaxAge        int      `json:"maxAge"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

// MyProfile is the owner's view, including private settings.
type MyProfile struct {
	UserID       string      `json:"userId"`
	FirstName    string      `json:"firstName"`
	Birthdate    string      `json:"birthdate"`
	Age          int         `json:"age"`
	Gender       string      `json:"gender"`
	Bio          string      `json:"bio"`
	JobTitle     string      `json:"jobTitle"`
	City         string      `json:"city"`
	HasLocation  bool        `json:"hasLocation"`
	IsVisible    bool        `json:"isVisible"`
	ShowDistance bool        `json:"showDistance"`
	Interests    []Interest  `json:"interests"`
	Photos       []Photo     `json:"photos"`
	Preferences  Preferences `json:"preferences"`
	IsComplete   bool        `json:"isComplete"`
	UpdatedAt    time.Time   `json:"updatedAt"`
}

// Card is what other members see. It never contains coordinates, the
// birthdate or contact details; distance is rounded.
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

type UpsertProfileInput struct {
	FirstName   string `json:"firstName" binding:"required,max=200"`
	Birthdate   string `json:"birthdate" binding:"required,max=10"`
	Gender      string `json:"gender" binding:"required,max=20"`
	Bio         string `json:"bio" binding:"max=2000"`
	JobTitle    string `json:"jobTitle" binding:"max=400"`
	City        string `json:"city" binding:"max=400"`
	InterestIDs []int  `json:"interestIds" binding:"max=20"`
}

type PreferencesInput struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	MinAge        int      `json:"minAge" binding:"required"`
	MaxAge        int      `json:"maxAge" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type PrivacyInput struct {
	IsVisible    *bool `json:"isVisible" binding:"required"`
	ShowDistance *bool `json:"showDistance" binding:"required"`
}

type LocationInput struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      *string  `json:"city" binding:"omitempty,max=400"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}

// profileRecord is the normalized, validated data persisted by the repository.
type profileRecord struct {
	FirstName   string
	Birthdate   time.Time
	Gender      string
	Bio         string
	JobTitle    string
	City        string
	InterestIDs []int
}

type storedProfile struct {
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
	Preferences  Preferences
}

type storedCard struct {
	UserID     string
	FirstName  string
	Birthdate  time.Time
	Gender     string
	Bio        string
	JobTitle   string
	City       string
	IsDemo     bool
	DistanceKm *float64
}

type storedPhoto struct {
	ID       string
	UserID   string
	Position int
}
