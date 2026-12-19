package profiles

import "time"

var Genders = []string{"woman", "man", "nonbinary"}

type Interest struct {
	ID    int    `json:"id"`
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type CardInterest struct {
	Interest
	Shared bool `json:"shared"`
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

type Settings struct {
	Discoverable bool `json:"discoverable"`
	ShowDistance bool `json:"showDistance"`
}

// OwnProfile is what a user sees about themself.
type OwnProfile struct {
	UserID      string      `json:"userId"`
	FirstName   string      `json:"firstName"`
	Birthdate   *string     `json:"birthdate"`
	Age         *int        `json:"age"`
	Gender      *string     `json:"gender"`
	Bio         string      `json:"bio"`
	JobTitle    string      `json:"jobTitle"`
	City        string      `json:"city"`
	HasLocation bool        `json:"hasLocation"`
	Interests   []Interest  `json:"interests"`
	Photos      []Photo     `json:"photos"`
	Preferences Preferences `json:"preferences"`
	Settings    Settings    `json:"settings"`
	Complete    bool        `json:"complete"`
	Missing     []string    `json:"missing"`
}

// Card is the public view of another user. It never contains coordinates,
// e-mail or birthdate; distance is rounded to whole kilometres.
type Card struct {
	UserID         string         `json:"userId"`
	FirstName      string         `json:"firstName"`
	Age            int            `json:"age"`
	Gender         string         `json:"gender"`
	Bio            string         `json:"bio"`
	JobTitle       string         `json:"jobTitle"`
	City           string         `json:"city"`
	DistanceKm     *int           `json:"distanceKm"`
	RecentlyActive bool           `json:"recentlyActive"`
	IsDemo         bool           `json:"isDemo"`
	Interests      []CardInterest `json:"interests"`
	Photos         []Photo        `json:"photos"`
}

type UpdateProfileRequest struct {
	FirstName   *string `json:"firstName" binding:"omitempty,max=200"`
	Birthdate   *string `json:"birthdate" binding:"omitempty,max=10"`
	Gender      *string `json:"gender" binding:"omitempty,max=20"`
	Bio         *string `json:"bio" binding:"omitempty,max=2000"`
	JobTitle    *string `json:"jobTitle" binding:"omitempty,max=300"`
	City        *string `json:"city" binding:"omitempty,max=300"`
	InterestIDs *[]int  `json:"interestIds" binding:"omitempty,max=50"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      *string  `json:"city" binding:"omitempty,max=300"`
}

type UpdatePreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type UpdateSettingsRequest struct {
	Discoverable *bool `json:"discoverable" binding:"required"`
	ShowDistance *bool `json:"showDistance" binding:"required"`
}

// ProfilePatch is a validated UpdateProfileRequest.
type ProfilePatch struct {
	FirstName   *string
	Birthdate   *time.Time
	Gender      *string
	Bio         *string
	JobTitle    *string
	City        *string
	InterestIDs *[]int
}

// storedProfile mirrors the profiles row plus derived fields.
type storedProfile struct {
	FirstName    string
	Birthdate    *time.Time
	Gender       *string
	Bio          string
	JobTitle     string
	City         string
	HasLocation  bool
	Discoverable bool
	ShowDistance bool
	Preferences  Preferences
}

type storedPhoto struct {
	ID       string
	UserID   string
	Position int
	Width    int
	Height   int
}
