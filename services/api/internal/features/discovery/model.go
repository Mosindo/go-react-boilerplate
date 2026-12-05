package discovery

import "example.com/api/internal/features/profiles"

const (
	DefaultBatch   = 10
	MaxBatch       = 20
	MaxExcludedIDs = 30
)

type CandidatesResponse struct {
	Candidates []profiles.Card `json:"candidates"`
}

type candidate struct {
	UserID string
	Score  float64
}
