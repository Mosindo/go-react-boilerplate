package profiles

import "time"

const (
	MinAge           = 18
	MaxAge           = 99
	MaxInterests     = 10
	MaxBioRunes      = 500
	MaxFirstName     = 40
	MaxShortText     = 60
	MinDistanceKm    = 1
	MaxDistanceKm    = 500
	DefaultDistance  = 50
	locationDecimals = 100.0 // coordinates are rounded to 0.01° (~1 km)
)

var (
	Genders     = []string{"woman", "man", "nonbinary"}
	LookingFors = []string{"serious", "casual", "friends", "unsure"}
)

type Interest struct {
	Slug     string `json:"slug"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

// Profile is the owner's full view, including private preferences.
type Profile struct {
	UserID        string
	FirstName     string
	BirthDate     time.Time
	Gender        string
	Bio           string
	JobTitle      string
	City          string
	LookingFor    string
	Latitude      *float64
	Longitude     *float64
	InterestedIn  []string
	AgeMin        int
	AgeMax        int
	MaxDistanceKm int
	IsVisible     bool
	IsDemo        bool
	Interests     []Interest
	Photos        []Photo
}

// Input is a validated, normalized profile update.
type Input struct {
	FirstName     string
	BirthDate     time.Time
	Gender        string
	Bio           string
	JobTitle      string
	City          string
	LookingFor    string
	InterestedIn  []string
	AgeMin        int
	AgeMax        int
	MaxDistanceKm int
	Interests     []string
}

// Card is what other members can see. It never contains exact coordinates,
// birth date or preferences.
type Card struct {
	UserID     string     `json:"userId"`
	FirstName  string     `json:"firstName"`
	Age        int        `json:"age"`
	Gender     string     `json:"gender"`
	Bio        string     `json:"bio"`
	JobTitle   string     `json:"jobTitle"`
	City       string     `json:"city"`
	LookingFor string     `json:"lookingFor"`
	DistanceKm *int       `json:"distanceKm"`
	Interests  []Interest `json:"interests"`
	Photos     []Photo    `json:"photos"`
	IsDemo     bool       `json:"isDemo"`
}

type UpsertRequest struct {
	FirstName     string   `json:"firstName" binding:"required,max=200"`
	BirthDate     string   `json:"birthDate" binding:"required,max=10"`
	Gender        string   `json:"gender" binding:"required,max=20"`
	Bio           string   `json:"bio" binding:"max=2000"`
	JobTitle      string   `json:"jobTitle" binding:"max=200"`
	City          string   `json:"city" binding:"max=200"`
	LookingFor    string   `json:"lookingFor" binding:"max=20"`
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
	Interests     []string `json:"interests" binding:"max=20"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type VisibilityRequest struct {
	IsVisible *bool `json:"isVisible" binding:"required"`
}

type ProfileResponse struct {
	UserID        string     `json:"userId"`
	FirstName     string     `json:"firstName"`
	BirthDate     string     `json:"birthDate"`
	Age           int        `json:"age"`
	Gender        string     `json:"gender"`
	Bio           string     `json:"bio"`
	JobTitle      string     `json:"jobTitle"`
	City          string     `json:"city"`
	LookingFor    string     `json:"lookingFor"`
	HasLocation   bool       `json:"hasLocation"`
	InterestedIn  []string   `json:"interestedIn"`
	AgeMin        int        `json:"ageMin"`
	AgeMax        int        `json:"ageMax"`
	MaxDistanceKm int        `json:"maxDistanceKm"`
	IsVisible     bool       `json:"isVisible"`
	Interests     []Interest `json:"interests"`
	Photos        []Photo    `json:"photos"`
}

type MyProfileResponse struct {
	Profile    *ProfileResponse `json:"profile"`
	IsComplete bool             `json:"isComplete"`
}
