package profiles

import "time"

// Allowed enumerations, mirrored by database CHECK constraints.
var (
	Genders           = []string{"woman", "man", "nonbinary"}
	RelationshipGoals = []string{"long_term", "short_term", "friendship", "unsure"}
)

const (
	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxDistanceKm   = 500
	DefaultDistance = 50
)

type Interest struct {
	ID     int    `json:"id"`
	Slug   string `json:"slug"`
	Label  string `json:"label"`
	Shared bool   `json:"shared,omitempty"`
}

// Profile is the owner's full view of their own profile.
type Profile struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	City             string
	RelationshipGoal string
	HasLocation      bool
	IsVisible        bool
	HideDistance     bool
	PhotoIDs         []string
	Interests        []Interest
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Card is what other members can see. It never contains coordinates,
// birthdate or e-mail: only a computed age and an approximate distance.
type Card struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	City             string
	RelationshipGoal string
	DistanceKm       *float64
	PhotoIDs         []string
	Interests        []Interest
}

type Preferences struct {
	InterestedIn   []string
	MinAge         int
	MaxAge         int
	MaxDistanceKm  int
	NotifyMatches  bool
	NotifyMessages bool
}

type ProfileInput struct {
	FirstName        string
	Birthdate        string
	Gender           string
	Bio              string
	JobTitle         string
	City             string
	RelationshipGoal string
	InterestIDs      []int
}

// ---- HTTP payloads ----

type UpsertProfileRequest struct {
	FirstName        string `json:"firstName"`
	Birthdate        string `json:"birthdate"`
	Gender           string `json:"gender"`
	Bio              string `json:"bio"`
	JobTitle         string `json:"jobTitle"`
	City             string `json:"city"`
	RelationshipGoal string `json:"relationshipGoal"`
	InterestIDs      []int  `json:"interestIds"`
}

type PreferencesRequest struct {
	InterestedIn   []string `json:"interestedIn"`
	MinAge         int      `json:"minAge"`
	MaxAge         int      `json:"maxAge"`
	MaxDistanceKm  int      `json:"maxDistanceKm"`
	NotifyMatches  *bool    `json:"notifyMatches"`
	NotifyMessages *bool    `json:"notifyMessages"`
}

type PrivacyRequest struct {
	IsVisible    *bool `json:"isVisible"`
	HideDistance *bool `json:"hideDistance"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type PhotoResponse struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}

type MyProfileResponse struct {
	UserID           string          `json:"userId"`
	FirstName        string          `json:"firstName"`
	Birthdate        string          `json:"birthdate"`
	Age              int             `json:"age"`
	Gender           string          `json:"gender"`
	Bio              string          `json:"bio"`
	JobTitle         string          `json:"jobTitle"`
	City             string          `json:"city"`
	RelationshipGoal string          `json:"relationshipGoal"`
	HasLocation      bool            `json:"hasLocation"`
	IsVisible        bool            `json:"isVisible"`
	HideDistance     bool            `json:"hideDistance"`
	IsComplete       bool            `json:"isComplete"`
	Photos           []PhotoResponse `json:"photos"`
	Interests        []Interest      `json:"interests"`
}

type CardResponse struct {
	UserID           string          `json:"userId"`
	FirstName        string          `json:"firstName"`
	Age              int             `json:"age"`
	Gender           string          `json:"gender"`
	Bio              string          `json:"bio"`
	JobTitle         string          `json:"jobTitle"`
	City             string          `json:"city"`
	RelationshipGoal string          `json:"relationshipGoal"`
	DistanceKm       *int            `json:"distanceKm"`
	Photos           []PhotoResponse `json:"photos"`
	Interests        []Interest      `json:"interests"`
}

type PreferencesResponse struct {
	InterestedIn   []string `json:"interestedIn"`
	MinAge         int      `json:"minAge"`
	MaxAge         int      `json:"maxAge"`
	MaxDistanceKm  int      `json:"maxDistanceKm"`
	NotifyMatches  bool     `json:"notifyMatches"`
	NotifyMessages bool     `json:"notifyMessages"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}
