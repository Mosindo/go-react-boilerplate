package profiles

import "time"

var Genders = []string{"woman", "man", "nonbinary"}

const (
	MinAge         = 18
	MaxAge         = 99
	MaxInterests   = 10
	MaxFirstName   = 40
	MaxBio         = 500
	MaxJobTitle    = 60
	MaxCity        = 80
	MaxDistanceKm  = 500
	DefaultMaxDist = 50
)

type Interest struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Position int    `json:"position"`
}

// Card is the public view of another member. It never contains coordinates,
// email or birthdate: only an age and an approximate distance.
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

type OwnProfile struct {
	FirstName   string     `json:"firstName"`
	Birthdate   string     `json:"birthdate"`
	Age         int        `json:"age"`
	Gender      string     `json:"gender"`
	Bio         string     `json:"bio"`
	JobTitle    string     `json:"jobTitle"`
	City        string     `json:"city"`
	Interests   []Interest `json:"interests"`
	HasLocation bool       `json:"hasLocation"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

type Settings struct {
	Discoverable bool `json:"discoverable"`
	ShowDistance bool `json:"showDistance"`
}

type Onboarding struct {
	HasProfile     bool `json:"hasProfile"`
	HasPreferences bool `json:"hasPreferences"`
	HasPhoto       bool `json:"hasPhoto"`
	Complete       bool `json:"complete"`
}

type MyProfileResponse struct {
	Profile     *OwnProfile  `json:"profile"`
	Preferences *Preferences `json:"preferences"`
	Settings    Settings     `json:"settings"`
	Photos      []Photo      `json:"photos"`
	Onboarding  Onboarding   `json:"onboarding"`
}

type ProfileInput struct {
	FirstName string   `json:"firstName" binding:"required,max=200"`
	Birthdate string   `json:"birthdate" binding:"required,max=10"`
	Gender    string   `json:"gender" binding:"required,max=20"`
	Bio       string   `json:"bio" binding:"max=2000"`
	JobTitle  string   `json:"jobTitle" binding:"max=200"`
	City      string   `json:"city" binding:"max=200"`
	Interests []string `json:"interests" binding:"max=20,dive,max=40"`
}

type PreferencesInput struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,min=1,max=3,dive,max=20"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type LocationInput struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type SettingsInput struct {
	Discoverable *bool `json:"discoverable"`
	ShowDistance *bool `json:"showDistance"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}

// storedProfile is the repository representation of a profile row.
type storedProfile struct {
	FirstName    string
	Birthdate    time.Time
	Gender       string
	Bio          string
	JobTitle     string
	City         string
	HasLocation  bool
	Discoverable bool
	ShowDistance bool
	Interests    []Interest
}

type storedPhoto struct {
	ID         string
	UserID     string
	StorageKey string
	Width      int
	Height     int
	Position   int
}

type storedCard struct {
	UserID     string
	FirstName  string
	Birthdate  time.Time
	Gender     string
	Bio        string
	JobTitle   string
	City       string
	DistanceKm *float64
	IsDemo     bool
	Interests  []Interest
}
