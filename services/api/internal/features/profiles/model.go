package profiles

import "time"

var Genders = []string{"woman", "man", "nonbinary"}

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

// Profile is the owner's own editable profile.
type Profile struct {
	FirstName         string     `json:"firstName"`
	Birthdate         string     `json:"birthdate"`
	Age               int        `json:"age"`
	Gender            string     `json:"gender"`
	Bio               string     `json:"bio"`
	JobTitle          string     `json:"jobTitle"`
	City              string     `json:"city"`
	HasLocation       bool       `json:"hasLocation"`
	LocationUpdatedAt *time.Time `json:"locationUpdatedAt,omitempty"`
}

type Preferences struct {
	InterestedIn   []string `json:"interestedIn"`
	AgeMin         int      `json:"ageMin"`
	AgeMax         int      `json:"ageMax"`
	MaxDistanceKm  int      `json:"maxDistanceKm"`
	IsDiscoverable bool     `json:"isDiscoverable"`
	ShowDistance   bool     `json:"showDistance"`
}

type Completion struct {
	HasProfile     bool `json:"hasProfile"`
	HasPreferences bool `json:"hasPreferences"`
	PhotoCount     int  `json:"photoCount"`
	IsComplete     bool `json:"isComplete"`
}

type OwnProfileResponse struct {
	Profile     *Profile    `json:"profile"`
	Preferences Preferences `json:"preferences"`
	Photos      []Photo     `json:"photos"`
	Interests   []Interest  `json:"interests"`
	Completion  Completion  `json:"completion"`
}

// PublicProfile is what other members may see. It never contains contact
// details, birthdate or coordinates.
type PublicProfile struct {
	UserID     string     `json:"userId"`
	FirstName  string     `json:"firstName"`
	Age        int        `json:"age"`
	Gender     string     `json:"gender"`
	Bio        string     `json:"bio"`
	JobTitle   string     `json:"jobTitle"`
	City       string     `json:"city"`
	DistanceKm *int       `json:"distanceKm"`
	IsDemo     bool       `json:"isDemo"`
	Photos     []Photo    `json:"photos"`
	Interests  []Interest `json:"interests"`
}

type UpdateProfileRequest struct {
	FirstName string   `json:"firstName" binding:"max=200"`
	Birthdate string   `json:"birthdate" binding:"max=20"`
	Gender    string   `json:"gender" binding:"max=20"`
	Bio       string   `json:"bio" binding:"max=2000"`
	JobTitle  string   `json:"jobTitle" binding:"max=400"`
	City      string   `json:"city" binding:"max=400"`
	Interests []string `json:"interests" binding:"max=30,dive,max=40"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type UpdatePreferencesRequest struct {
	InterestedIn   []string `json:"interestedIn" binding:"max=5,dive,max=20"`
	AgeMin         int      `json:"ageMin"`
	AgeMax         int      `json:"ageMax"`
	MaxDistanceKm  int      `json:"maxDistanceKm"`
	IsDiscoverable *bool    `json:"isDiscoverable" binding:"required"`
	ShowDistance   *bool    `json:"showDistance" binding:"required"`
}

// ProfileInput is a validated, normalised UpdateProfileRequest.
type ProfileInput struct {
	FirstName string
	Birthdate time.Time
	Gender    string
	Bio       string
	JobTitle  string
	City      string
	Interests []string
}

// Card is the raw row data used to build PublicProfile values.
type Card struct {
	UserID       string
	FirstName    string
	Birthdate    time.Time
	Gender       string
	Bio          string
	JobTitle     string
	City         string
	IsDemo       bool
	ShowDistance bool
	DistanceKm   *float64
}
