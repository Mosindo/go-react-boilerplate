package profiles

import "time"

const (
	GenderWoman     = "woman"
	GenderMan       = "man"
	GenderNonBinary = "nonbinary"
)

var Genders = []string{GenderWoman, GenderMan, GenderNonBinary}

type Interest struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumbUrl"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Position int    `json:"position"`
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

// MyProfile is the owner's view: it includes preferences and settings but
// still never echoes stored coordinates.
type MyProfile struct {
	UserID            string      `json:"userId"`
	FirstName         string      `json:"firstName"`
	Birthdate         string      `json:"birthdate"`
	Age               int         `json:"age"`
	Gender            string      `json:"gender"`
	Bio               string      `json:"bio"`
	JobTitle          string      `json:"jobTitle"`
	City              string      `json:"city"`
	HasLocation       bool        `json:"hasLocation"`
	LocationUpdatedAt *time.Time  `json:"locationUpdatedAt,omitempty"`
	Photos            []Photo     `json:"photos"`
	Interests         []Interest  `json:"interests"`
	Preferences       Preferences `json:"preferences"`
	Settings          Settings    `json:"settings"`
}

// PublicProfile is what other members can see.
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

type UpsertProfileRequest struct {
	FirstName   string      `json:"firstName"`
	Birthdate   string      `json:"birthdate"`
	Gender      string      `json:"gender"`
	Bio         string      `json:"bio"`
	JobTitle    string      `json:"jobTitle"`
	City        string      `json:"city"`
	InterestIDs []int       `json:"interestIds"`
	Preferences Preferences `json:"preferences"`
	Settings    *Settings   `json:"settings"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      *string  `json:"city"`
}
