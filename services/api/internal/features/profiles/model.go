package profiles

import "time"

const (
	GenderWoman     = "woman"
	GenderMan       = "man"
	GenderNonbinary = "nonbinary"
)

var Genders = []string{GenderWoman, GenderMan, GenderNonbinary}

type Profile struct {
	UserID      string
	FirstName   string
	Birthdate   time.Time
	Gender      string
	Bio         string
	JobTitle    string
	HeightCm    *int
	City        string
	HasLocation bool
	UpdatedAt   time.Time
}

type Preferences struct {
	InterestedIn  []string
	MinAge        int
	MaxAge        int
	MaxDistanceKm int
	Discoverable  bool
	ShowDistance  bool
	ReadReceipts  bool
}

type Interest struct {
	ID    int    `json:"id"`
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type Photo struct {
	ID         string
	StorageKey string
	Position   int
	Width      int
	Height     int
}

// PublicProfile is what other members may see. It never contains email or coordinates.
type PublicProfile struct {
	UserID     string
	FirstName  string
	Birthdate  time.Time
	Gender     string
	Bio        string
	JobTitle   string
	HeightCm   *int
	City       string
	IsDemo     bool
	DistanceKm *float64
	Photos     []Photo
	Interests  []Interest
	LastActive time.Time
}

// ---- HTTP payloads ----

type UpsertProfileRequest struct {
	FirstName   string `json:"firstName" binding:"required,max=200"`
	Birthdate   string `json:"birthdate" binding:"required,max=10"`
	Gender      string `json:"gender" binding:"required,max=20"`
	Bio         string `json:"bio" binding:"max=2000"`
	JobTitle    string `json:"jobTitle" binding:"max=200"`
	HeightCm    *int   `json:"heightCm"`
	City        string `json:"city" binding:"max=200"`
	InterestIDs []int  `json:"interestIds" binding:"max=50"`
}

type UpdatePreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	MinAge        int      `json:"minAge" binding:"required"`
	MaxAge        int      `json:"maxAge" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
	Discoverable  *bool    `json:"discoverable" binding:"required"`
	ShowDistance  *bool    `json:"showDistance" binding:"required"`
	ReadReceipts  *bool    `json:"readReceipts" binding:"required"`
}

type UpdateLocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      *string  `json:"city" binding:"omitempty,max=200"`
}

type PhotoResponse struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type OwnProfileResponse struct {
	FirstName   string `json:"firstName"`
	Birthdate   string `json:"birthdate"`
	Age         int    `json:"age"`
	Gender      string `json:"gender"`
	Bio         string `json:"bio"`
	JobTitle    string `json:"jobTitle"`
	HeightCm    *int   `json:"heightCm"`
	City        string `json:"city"`
	HasLocation bool   `json:"hasLocation"`
}

type PreferencesResponse struct {
	InterestedIn  []string `json:"interestedIn"`
	MinAge        int      `json:"minAge"`
	MaxAge        int      `json:"maxAge"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
	Discoverable  bool     `json:"discoverable"`
	ShowDistance  bool     `json:"showDistance"`
	ReadReceipts  bool     `json:"readReceipts"`
}

type OnboardingResponse struct {
	Profile  bool `json:"profile"`
	Photos   bool `json:"photos"`
	Location bool `json:"location"`
	Complete bool `json:"complete"`
}

type MyProfileResponse struct {
	Profile     *OwnProfileResponse `json:"profile"`
	Photos      []PhotoResponse     `json:"photos"`
	Interests   []Interest          `json:"interests"`
	Preferences PreferencesResponse `json:"preferences"`
	Onboarding  OnboardingResponse  `json:"onboarding"`
}

type PublicInterestResponse struct {
	ID     int    `json:"id"`
	Label  string `json:"label"`
	Shared bool   `json:"shared"`
}

type PublicProfileResponse struct {
	UserID     string                   `json:"userId"`
	FirstName  string                   `json:"firstName"`
	Age        int                      `json:"age"`
	Gender     string                   `json:"gender"`
	Bio        string                   `json:"bio"`
	JobTitle   string                   `json:"jobTitle"`
	HeightCm   *int                     `json:"heightCm"`
	City       string                   `json:"city"`
	DistanceKm *int                     `json:"distanceKm"`
	IsDemo     bool                     `json:"isDemo"`
	Photos     []PhotoResponse          `json:"photos"`
	Interests  []PublicInterestResponse `json:"interests"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}
