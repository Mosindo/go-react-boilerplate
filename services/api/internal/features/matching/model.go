package matching

import "time"

// Viewer is the requesting user's discovery context.
type Viewer struct {
	UserID        string
	Gender        string
	Birthdate     time.Time
	InterestedIn  []string
	AgeMin        int
	AgeMax        int
	MaxDistanceKm int
	Latitude      float64
	Longitude     float64
	IsComplete    bool
}

// Candidate is a profile that passed every hard filter, with ranking signals.
type Candidate struct {
	UserID          string
	DistanceKm      float64
	LastActiveAt    time.Time
	LikedViewer     bool
	SharedInterests int
	Score           float64
}

type CardPhoto struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type CardInterest struct {
	ID     int    `json:"id"`
	Label  string `json:"label"`
	Shared bool   `json:"shared"`
}

// ProfileCard is the public view of a profile. It never contains e-mail,
// birthdate or coordinates: only age and a coarse distance.
type ProfileCard struct {
	UserID     string         `json:"userId"`
	FirstName  string         `json:"firstName"`
	Age        int            `json:"age"`
	Gender     string         `json:"gender"`
	Bio        string         `json:"bio"`
	JobTitle   string         `json:"jobTitle"`
	City       string         `json:"city"`
	DistanceKm *int           `json:"distanceKm"`
	Photos     []CardPhoto    `json:"photos"`
	Interests  []CardInterest `json:"interests"`
	IsDemo     bool           `json:"isDemo"`
}

type DiscoveryResponse struct {
	Profiles []ProfileCard `json:"profiles"`
}

type SwipeRequest struct {
	TargetUserID string `json:"targetUserId" binding:"required,uuid"`
	Action       string `json:"action" binding:"required,oneof=like pass"`
}

type MatchSummary struct {
	MatchID        string          `json:"matchId"`
	ConversationID string          `json:"conversationId"`
	MatchedAt      time.Time       `json:"matchedAt"`
	User           MatchUser       `json:"user"`
	LastMessage    *MessagePreview `json:"lastMessage"`
	UnreadCount    int             `json:"unreadCount"`
	SortAt         time.Time       `json:"-"`
}

type MatchUser struct {
	ID        string `json:"id"`
	FirstName string `json:"firstName"`
	Age       int    `json:"age"`
	PhotoURL  string `json:"photoUrl"`
	IsDemo    bool   `json:"isDemo"`
}

type MessagePreview struct {
	Body      string    `json:"body"`
	SenderID  string    `json:"senderId"`
	CreatedAt time.Time `json:"createdAt"`
}

type SwipeResponse struct {
	Matched bool          `json:"matched"`
	Match   *MatchSummary `json:"match,omitempty"`
}

type MatchesResponse struct {
	Matches    []MatchSummary `json:"matches"`
	NextCursor *string        `json:"nextCursor"`
}
