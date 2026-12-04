package profiles

import "time"

var Genders = []string{"woman", "man", "nonbinary"}

type Interest struct {
	ID    int    `json:"id"`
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

// PublicProfile is what other users can see. It never contains coordinates,
// e-mail or birthdate.
type PublicProfile struct {
	ID         string     `json:"id"`
	FirstName  string     `json:"firstName"`
	Age        int        `json:"age"`
	Gender     string     `json:"gender"`
	Bio        string     `json:"bio"`
	JobTitle   string     `json:"jobTitle"`
	City       string     `json:"city"`
	DistanceKm *int       `json:"distanceKm"`
	IsDemo     bool       `json:"isDemo"`
	Interests  []Interest `json:"interests"`
	Photos     []Photo    `json:"photos"`
}

type OwnProfile struct {
	FirstName    string     `json:"firstName"`
	Birthdate    string     `json:"birthdate"`
	Age          int        `json:"age"`
	Gender       string     `json:"gender"`
	Bio          string     `json:"bio"`
	JobTitle     string     `json:"jobTitle"`
	City         string     `json:"city"`
	HasLocation  bool       `json:"hasLocation"`
	Discoverable bool       `json:"discoverable"`
	ShowDistance bool       `json:"showDistance"`
	Interests    []Interest `json:"interests"`
	Photos       []Photo    `json:"photos"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

func DefaultPreferences() Preferences {
	return Preferences{InterestedIn: append([]string{}, Genders...), AgeMin: 18, AgeMax: 99, MaxDistanceKm: 50}
}

type MyProfileResponse struct {
	Profile     *OwnProfile `json:"profile"`
	Preferences Preferences `json:"preferences"`
	Complete    bool        `json:"complete"`
}

type UpsertProfileRequest struct {
	FirstName   string `json:"firstName" binding:"required,max=80"`
	Birthdate   string `json:"birthdate" binding:"required,max=10"`
	Gender      string `json:"gender" binding:"required,max=16"`
	Bio         string `json:"bio" binding:"max=1000"`
	JobTitle    string `json:"jobTitle" binding:"max=120"`
	City        string `json:"city" binding:"max=160"`
	InterestIDs []int  `json:"interestIds" binding:"max=20"`
}

type PreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,min=1,max=3"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      string   `json:"city" binding:"max=160"`
}

type PrivacyRequest struct {
	Discoverable *bool `json:"discoverable" binding:"required"`
	ShowDistance *bool `json:"showDistance" binding:"required"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}

// ProfileInput is the validated, normalised form of UpsertProfileRequest.
type ProfileInput struct {
	FirstName   string
	Birthdate   time.Time
	Gender      string
	Bio         string
	JobTitle    string
	City        string
	InterestIDs []int
}
