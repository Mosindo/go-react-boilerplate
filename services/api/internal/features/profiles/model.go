package profiles

import "time"

const (
	GenderWoman     = "woman"
	GenderMan       = "man"
	GenderNonbinary = "nonbinary"
)

var Genders = []string{GenderWoman, GenderMan, GenderNonbinary}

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

// StoredPhoto is a photo row before its signed URL is generated.
type StoredPhoto struct {
	ID         string
	UserID     string
	StorageKey string
	Position   int
	Width      int
	Height     int
}

type Account struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

type OwnProfile struct {
	FirstName      string     `json:"firstName"`
	Birthdate      string     `json:"birthdate"`
	Age            int        `json:"age"`
	Gender         string     `json:"gender"`
	Bio            string     `json:"bio"`
	City           *string    `json:"city"`
	HasLocation    bool       `json:"hasLocation"`
	IsDiscoverable bool       `json:"isDiscoverable"`
	ShowDistance   bool       `json:"showDistance"`
	Interests      []Interest `json:"interests"`
}

type Preferences struct {
	InterestedIn  []string `json:"interestedIn"`
	MinAge        int      `json:"minAge"`
	MaxAge        int      `json:"maxAge"`
	MaxDistanceKm int      `json:"maxDistanceKm"`
}

// Me is the full private view of the authenticated user.
type Me struct {
	User        Account      `json:"user"`
	Profile     *OwnProfile  `json:"profile"`
	Preferences *Preferences `json:"preferences"`
	Photos      []Photo      `json:"photos"`
	IsComplete  bool         `json:"isComplete"`
}

// PublicProfile is what other members can see. It never contains the email,
// birthdate or coordinates; distance is approximate.
type PublicProfile struct {
	ID         string     `json:"id"`
	FirstName  string     `json:"firstName"`
	Age        int        `json:"age"`
	Gender     string     `json:"gender"`
	Bio        string     `json:"bio"`
	City       *string    `json:"city"`
	DistanceKm *int       `json:"distanceKm"`
	Interests  []Interest `json:"interests"`
	Photos     []Photo    `json:"photos"`
	// IsDemo flags seeded demonstration accounts so they are never mistaken for real members.
	IsDemo bool `json:"isDemo"`
}

type ProfileInput struct {
	FirstName string   `json:"firstName" binding:"required,max=200"`
	Birthdate string   `json:"birthdate" binding:"required,max=10"`
	Gender    string   `json:"gender" binding:"required,max=20"`
	Bio       string   `json:"bio" binding:"max=2000"`
	Interests []string `json:"interests" binding:"max=20,dive,max=40"`
}

type PreferencesInput struct {
	InterestedIn  []string `json:"interestedIn" binding:"required,min=1,max=3,dive,max=20"`
	MinAge        int      `json:"minAge" binding:"required"`
	MaxAge        int      `json:"maxAge" binding:"required"`
	MaxDistanceKm int      `json:"maxDistanceKm" binding:"required"`
}

type LocationInput struct {
	Latitude  *float64 `json:"latitude" binding:"required"`
	Longitude *float64 `json:"longitude" binding:"required"`
	City      string   `json:"city" binding:"max=200"`
}

type PrivacyInput struct {
	IsDiscoverable *bool `json:"isDiscoverable" binding:"required"`
	ShowDistance   *bool `json:"showDistance" binding:"required"`
}

type InterestsResponse struct {
	Interests []Interest `json:"interests"`
}
