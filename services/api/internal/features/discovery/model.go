package discovery

import (
	"time"

	"example.com/api/internal/features/chat"
	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"
)

type PublicProfile struct {
	UserID           string              `json:"userId"`
	FirstName        string              `json:"firstName"`
	Age              int                 `json:"age"`
	Gender           string              `json:"gender"`
	Bio              string              `json:"bio"`
	City             string              `json:"city"`
	JobTitle         string              `json:"jobTitle"`
	HeightCm         *int                `json:"heightCm"`
	RelationshipGoal *string             `json:"relationshipGoal"`
	Interests        []profiles.Interest `json:"interests"`
	Photos           []profiles.Photo    `json:"photos"`
	DistanceKm       *int                `json:"distanceKm"`
	LikedYou         bool                `json:"likedYou"`
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId"`
	Action       string `json:"action"`
}

type SwipeResult struct {
	Matched      bool                      `json:"matched"`
	Conversation *chat.ConversationSummary `json:"conversation"`
}

type LikesPage struct {
	Profiles   []PublicProfile `json:"profiles"`
	NextCursor *string         `json:"nextCursor"`
}

// Viewer is the requesting user's matching context.
type Viewer struct {
	UserID     string
	FirstName  string
	Gender     string
	Birthdate  time.Time
	Latitude   *float64
	Longitude  *float64
	PhotoCount int
	Prefs      profiles.Preferences
}

// FeedQuery are the resolved filters for one discovery request.
type FeedQuery struct {
	Viewer      Viewer
	ViewerAge   int
	Earliest    time.Time
	Latest      time.Time
	MinLat      *float64
	MaxLat      *float64
	MinLon      *float64
	MaxLon      *float64
	MaxDistance int
	Limit       int
}

// candidateRow is a profile row returned by discovery queries.
type candidateRow struct {
	UserID           string
	FirstName        string
	Birthdate        time.Time
	Gender           string
	Bio              string
	City             string
	JobTitle         string
	HeightCm         *int
	RelationshipGoal *string
	DistanceKm       *float64
	LikedYou         bool
	SortAt           time.Time
	Interests        []profiles.Interest
	Photos           []profiles.StoredPhoto
}

// SwipeOutcome is what the repository reports after recording a swipe.
type SwipeOutcome struct {
	MatchID        string
	ConversationID string
	Notifications  []notificationRef
}

type notificationRef struct {
	UserID string
	Data   any
}
