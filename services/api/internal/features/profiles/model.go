package profiles

import "time"

var (
	Genders           = []string{"woman", "man", "nonbinary"}
	RelationshipGoals = []string{"serious", "casual", "friendship", "unsure"}
)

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

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	AgeMin        int      `json:"ageMin"`
	AgeMax        int      `json:"ageMax"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

// ProfileFields are the user-editable descriptive fields.
type ProfileFields struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	JobTitle         string
	RelationshipGoal string
	City             string
}

// OwnProfile is the full profile returned to its owner.
type OwnProfile struct {
	UserID           string      `json:"userId"`
	FirstName        string      `json:"firstName"`
	Birthdate        string      `json:"birthdate"`
	Age              int         `json:"age"`
	Gender           string      `json:"gender"`
	Bio              string      `json:"bio"`
	JobTitle         string      `json:"jobTitle"`
	RelationshipGoal string      `json:"relationshipGoal"`
	City             string      `json:"city"`
	HasLocation      bool        `json:"hasLocation"`
	IsVisible        bool        `json:"isVisible"`
	UnderReview      bool        `json:"underReview"`
	ShowDistance     bool        `json:"showDistance"`
	Interests        []Interest  `json:"interests"`
	Photos           []Photo     `json:"photos"`
	Preferences      Preferences `json:"preferences"`
	Complete         bool        `json:"complete"`
}

// PublicProfile is what other members see. It never contains the email,
// birthdate or coordinates.
type PublicProfile struct {
	UserID           string     `json:"userId"`
	FirstName        string     `json:"firstName"`
	Age              int        `json:"age"`
	Gender           string     `json:"gender"`
	Bio              string     `json:"bio"`
	JobTitle         string     `json:"jobTitle"`
	RelationshipGoal string     `json:"relationshipGoal"`
	City             string     `json:"city"`
	DistanceKm       *int       `json:"distanceKm"`
	Interests        []Interest `json:"interests"`
	SharedInterests  []string   `json:"sharedInterests"`
	Photos           []Photo    `json:"photos"`
	IsDemo           bool       `json:"isDemo"`
	MatchID          *string    `json:"matchId"`
}

type UpsertProfileRequest struct {
	FirstName        string `json:"firstName" binding:"required,max=200"`
	Birthdate        string `json:"birthdate" binding:"required,max=10"`
	Gender           string `json:"gender" binding:"required,max=20"`
	Bio              string `json:"bio" binding:"max=4000"`
	JobTitle         string `json:"jobTitle" binding:"max=400"`
	RelationshipGoal string `json:"relationshipGoal" binding:"max=20"`
	City             string `json:"city" binding:"max=400"`
}

type PreferencesRequest struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,max=3"`
	AgeMin        int      `json:"ageMin" binding:"required"`
	AgeMax        int      `json:"ageMax" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type LocationRequest struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      *string  `json:"city" binding:"omitempty,max=400"`
}

type InterestsRequest struct {
	Interests []string `json:"interests" binding:"max=20"`
}

type SettingsRequest struct {
	IsVisible    *bool `json:"isVisible" binding:"required"`
	ShowDistance *bool `json:"showDistance" binding:"required"`
}
