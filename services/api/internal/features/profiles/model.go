package profiles

import "time"

// Allowed enum values.
var (
	Genders           = []string{"woman", "man", "nonbinary"}
	RelationshipGoals = []string{"long_term", "short_term", "friendship", "undecided"}
)

const (
	MinAge          = 18
	MaxAge          = 99
	MaxInterests    = 10
	MaxPhotos       = 6
	MaxDistanceKm   = 500
	DefaultDistance = 50
)

type Interest struct {
	ID    int    `json:"id"`
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

// Photo is the viewer-facing representation of a stored photo.
type Photo struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	Position int    `json:"position"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// StoredPhoto is a photo row.
type StoredPhoto struct {
	ID         string
	UserID     string
	StorageKey string
	Position   int
	Width      int
	Height     int
}

// ToPhoto converts a stored photo using a URL builder.
func (p StoredPhoto) ToPhoto(urlFor func(string) string) Photo {
	return Photo{ID: p.ID, URL: urlFor(p.StorageKey), Position: p.Position, Width: p.Width, Height: p.Height}
}

type StoredProfile struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	City             string
	JobTitle         string
	HeightCm         *int
	RelationshipGoal *string
	HasLocation      bool
	IsVisible        bool
	UpdatedAt        time.Time
	Interests        []Interest
	Photos           []StoredPhoto
}

type OwnProfile struct {
	UserID           string     `json:"userId"`
	FirstName        string     `json:"firstName"`
	Birthdate        string     `json:"birthdate"`
	Age              int        `json:"age"`
	Gender           string     `json:"gender"`
	Bio              string     `json:"bio"`
	City             string     `json:"city"`
	JobTitle         string     `json:"jobTitle"`
	HeightCm         *int       `json:"heightCm"`
	RelationshipGoal *string    `json:"relationshipGoal"`
	Interests        []Interest `json:"interests"`
	Photos           []Photo    `json:"photos"`
	HasLocation      bool       `json:"hasLocation"`
	IsVisible        bool       `json:"isVisible"`
	IsComplete       bool       `json:"isComplete"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

type ProfileInput struct {
	FirstName        string  `json:"firstName"`
	Birthdate        string  `json:"birthdate"`
	Gender           string  `json:"gender"`
	Bio              string  `json:"bio"`
	City             string  `json:"city"`
	JobTitle         string  `json:"jobTitle"`
	HeightCm         *int    `json:"heightCm"`
	RelationshipGoal *string `json:"relationshipGoal"`
	InterestIDs      []int   `json:"interestIds"`
}

// ValidProfile is a validated, normalised ProfileInput.
type ValidProfile struct {
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	City             string
	JobTitle         string
	HeightCm         *int
	RelationshipGoal *string
	InterestIDs      []int
}

type LocationInput struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type VisibilityInput struct {
	IsVisible *bool `json:"isVisible"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	MinAge        int      `json:"minAge"`
	MaxAge        int      `json:"maxAge"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

// DefaultPreferences are used until the user saves their own.
func DefaultPreferences() Preferences {
	return Preferences{InterestedIn: append([]string(nil), Genders...), MinAge: MinAge, MaxAge: MaxAge, MaxDistanceKm: DefaultDistance}
}
