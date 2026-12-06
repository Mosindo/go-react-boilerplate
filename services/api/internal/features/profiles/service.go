package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/media"
)

var ErrForbidden = errors.New("profile not visible")

type Service struct {
	repo        Repository
	signer      *media.Signer
	includeDemo bool
	now         func() time.Time
}

// NewService: includeDemo controls whether demo (seed) profiles are visible to
// regular members; it must be false in production.
func NewService(repo Repository, signer *media.Signer, includeDemo bool) *Service {
	return &Service{repo: repo, signer: signer, includeDemo: includeDemo, now: time.Now}
}

func (s *Service) IncludeDemo() bool { return s.includeDemo }

// Mine returns the caller's profile (nil when onboarding is not done yet).
func (s *Service) Mine(ctx context.Context, userID string) (*Profile, error) {
	p, err := s.repo.Get(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	interests, err := s.repo.LoadInterests(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.LoadPhotos(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	p.Interests = nonNil(interests[userID])
	p.Photos = s.photoRefs(photos)[userID]
	if p.Photos == nil {
		p.Photos = []Photo{}
	}
	return &p, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertRequest) (*Profile, error) {
	in, err := ValidateUpsert(req, s.now())
	if err != nil {
		return nil, err
	}
	if len(in.Interests) > 0 {
		known, err := s.repo.CountKnownInterests(ctx, in.Interests)
		if err != nil {
			return nil, err
		}
		if known != len(in.Interests) {
			return nil, ErrInvalidInterests
		}
	}
	if err := s.repo.Upsert(ctx, userID, in); err != nil {
		return nil, err
	}
	return s.Mine(ctx, userID)
}

func (s *Service) SetLocation(ctx context.Context, userID string, lat, lon float64) error {
	cLat, cLon, err := CoarsenLocation(lat, lon)
	if err != nil {
		return err
	}
	return s.repo.SetLocation(ctx, userID, &cLat, &cLon)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	return s.repo.SetLocation(ctx, userID, nil, nil)
}

func (s *Service) SetVisibility(ctx context.Context, userID string, visible bool) error {
	return s.repo.SetVisibility(ctx, userID, visible)
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) TouchActivity(ctx context.Context, userID string) error {
	return s.repo.TouchActivity(ctx, userID)
}

// View returns another member's public card if the viewer is allowed to see it.
func (s *Service) View(ctx context.Context, viewerID, targetID string) (Card, error) {
	if viewerID != targetID {
		ok, err := s.repo.CanView(ctx, viewerID, targetID, s.includeDemo)
		if err != nil {
			return Card{}, err
		}
		if !ok {
			return Card{}, ErrForbidden
		}
	}
	cards, err := s.Cards(ctx, viewerID, []string{targetID})
	if err != nil {
		return Card{}, err
	}
	if len(cards) == 0 {
		return Card{}, ErrNotFound
	}
	return cards[0], nil
}

// Cards builds public cards for userIDs (in the given order) with three batched
// queries, whatever the page size. Callers are responsible for authorization.
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error) {
	if len(userIDs) == 0 {
		return []Card{}, nil
	}
	ids := append([]string{viewerID}, userIDs...)
	base, err := s.repo.LoadBase(ctx, ids)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.LoadInterests(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.LoadPhotos(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	photoRefs := s.photoRefs(photos)

	byID := make(map[string]Profile, len(base))
	for _, p := range base {
		byID[p.UserID] = p
	}
	viewer, hasViewer := byID[viewerID]
	now := s.now()

	cards := make([]Card, 0, len(userIDs))
	for _, id := range userIDs {
		p, ok := byID[id]
		if !ok {
			continue
		}
		card := Card{
			UserID:     p.UserID,
			FirstName:  p.FirstName,
			Age:        Age(p.BirthDate, now),
			Gender:     p.Gender,
			Bio:        p.Bio,
			JobTitle:   p.JobTitle,
			City:       p.City,
			LookingFor: p.LookingFor,
			Interests:  nonNil(interests[id]),
			Photos:     photoRefs[id],
			IsDemo:     p.IsDemo,
		}
		if card.Photos == nil {
			card.Photos = []Photo{}
		}
		if hasViewer && id != viewerID && viewer.Latitude != nil && p.Latitude != nil {
			d := DisplayDistanceKm(DistanceKm(*viewer.Latitude, *viewer.Longitude, *p.Latitude, *p.Longitude))
			card.DistanceKm = &d
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func (s *Service) photoRefs(photos []storedPhoto) map[string][]Photo {
	out := make(map[string][]Photo)
	for _, ph := range photos {
		out[ph.UserID] = append(out[ph.UserID], Photo{ID: ph.ID, URL: s.signer.PhotoURL(ph.ID), Position: ph.Position})
	}
	return out
}

func nonNil(in []Interest) []Interest {
	if in == nil {
		return []Interest{}
	}
	return in
}

func IsComplete(p *Profile) bool {
	return p != nil && len(p.Photos) > 0
}

func ToResponse(p *Profile, now time.Time) *ProfileResponse {
	if p == nil {
		return nil
	}
	return &ProfileResponse{
		UserID:        p.UserID,
		FirstName:     p.FirstName,
		BirthDate:     p.BirthDate.Format("2006-01-02"),
		Age:           Age(p.BirthDate, now),
		Gender:        p.Gender,
		Bio:           p.Bio,
		JobTitle:      p.JobTitle,
		City:          p.City,
		LookingFor:    p.LookingFor,
		HasLocation:   p.Latitude != nil,
		InterestedIn:  p.InterestedIn,
		AgeMin:        p.AgeMin,
		AgeMax:        p.AgeMax,
		MaxDistanceKm: p.MaxDistanceKm,
		IsVisible:     p.IsVisible,
		Interests:     p.Interests,
		Photos:        p.Photos,
	}
}
