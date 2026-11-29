package matching

import (
	"time"

	"example.com/api/internal/features/photos"
	"example.com/api/internal/features/profiles"
)

const (
	ActionLike = "like"
	ActionPass = "pass"
)

// Candidate holds the ranking features of a potential match.
type Candidate struct {
	UserID          string
	DistanceKm      float64
	SharedInterests int
	LastActiveAt    time.Time
	LikedViewer     bool
}

// Readiness explains why discovery may be empty for the viewer.
type Readiness struct {
	HasProfile     bool
	HasPreferences bool
	HasPhoto       bool
	HasLocation    bool
}

func (r Readiness) Ready() bool {
	return r.HasProfile && r.HasPreferences && r.HasPhoto && r.HasLocation
}

type MatchRow struct {
	ID             string
	ConversationID string
	PeerID         string
	CreatedAt      time.Time
	LastMessage    *LastMessage
	UnreadCount    int
	PeerLastReadAt *time.Time
}

type LastMessage struct {
	Content   string    `json:"content"`
	SenderID  string    `json:"senderId"`
	CreatedAt time.Time `json:"createdAt"`
}

type DecisionResult struct {
	Action         string
	AlreadyDecided bool
	Match          *MatchRow
}

// --- HTTP payloads ---

type DecideRequest struct {
	UserID string `json:"userId" binding:"required,uuid"`
	Action string `json:"action" binding:"required,oneof=like pass"`
}

type PeerView struct {
	UserID    string       `json:"userId"`
	FirstName string       `json:"firstName"`
	Age       int          `json:"age"`
	Photo     *photos.View `json:"photo"`
}

type MatchView struct {
	ID             string       `json:"id"`
	ConversationID string       `json:"conversationId"`
	CreatedAt      time.Time    `json:"createdAt"`
	Peer           PeerView     `json:"peer"`
	LastMessage    *LastMessage `json:"lastMessage"`
	UnreadCount    int          `json:"unreadCount"`
	PeerLastReadAt *time.Time   `json:"peerLastReadAt"`
}

type DiscoverResponse struct {
	Profiles  []profiles.Card `json:"profiles"`
	Readiness ReadinessView   `json:"readiness"`
}

type ReadinessView struct {
	Ready          bool `json:"ready"`
	HasProfile     bool `json:"hasProfile"`
	HasPreferences bool `json:"hasPreferences"`
	HasPhoto       bool `json:"hasPhoto"`
	HasLocation    bool `json:"hasLocation"`
}

type DecideResponse struct {
	Action         string     `json:"action"`
	AlreadyDecided bool       `json:"alreadyDecided"`
	Matched        bool       `json:"matched"`
	Match          *MatchView `json:"match,omitempty"`
}

type LikesReceivedResponse struct {
	Profiles []profiles.Card `json:"profiles"`
}

type MatchesResponse struct {
	Matches []MatchView `json:"matches"`
}

type ProfileResponse struct {
	Profile profiles.Card `json:"profile"`
	MatchID *string       `json:"matchId"`
	LikedMe bool          `json:"likedMe"`
	MyLike  *string       `json:"myDecision"`
}
