package profiles

import "time"

type Interest struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

type Photo struct {
	ID         string
	StorageKey string
	Width      int
	Height     int
	Position   int
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
	ShowDistance  bool     `json:"showDistance"`
	Discoverable  bool     `json:"discoverable"`
}

// Profile is the owner's complete view of their profile.
type Profile struct {
	UserID            string
	FirstName         string
	Birthdate         *time.Time
	Gender            string
	Bio               string
	JobTitle          string
	City              string
	HasLocation       bool
	LocationUpdatedAt *time.Time
	IsComplete        bool
	UnderReview       bool
	Photos            []Photo
	Interests         []Interest
	Preferences       Preferences
}

// UpdateProfileInput is a partial update: nil fields are left unchanged.
type UpdateProfileInput struct {
	FirstName   *string `json:"firstName"`
	Birthdate   *string `json:"birthdate"`
	Gender      *string `json:"gender"`
	Bio         *string `json:"bio"`
	JobTitle    *string `json:"jobTitle"`
	City        *string `json:"city"`
	InterestIDs *[]int  `json:"interestIds"`
}

type UpdatePreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
	ShowDistance  *bool    `json:"showDistance" binding:"required"`
	Discoverable  *bool    `json:"discoverable" binding:"required"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
}

type PhotoResponse struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Position int    `json:"position"`
}

type ProfileResponse struct {
	UserID            string          `json:"userId"`
	FirstName         string          `json:"firstName"`
	Birthdate         *string         `json:"birthdate"`
	Age               *int            `json:"age"`
	Gender            *string         `json:"gender"`
	Bio               string          `json:"bio"`
	JobTitle          string          `json:"jobTitle"`
	City              string          `json:"city"`
	HasLocation       bool            `json:"hasLocation"`
	LocationUpdatedAt *time.Time      `json:"locationUpdatedAt"`
	IsComplete        bool            `json:"isComplete"`
	UnderReview       bool            `json:"underReview"`
	Missing           []string        `json:"missing"`
	Photos            []PhotoResponse `json:"photos"`
	Interests         []Interest      `json:"interests"`
	Preferences       Preferences     `json:"preferences"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}
