package discovery

import "example.com/api/internal/features/profiles"

type FeedResponse struct {
	Profiles []profiles.Card `json:"profiles"`
}
