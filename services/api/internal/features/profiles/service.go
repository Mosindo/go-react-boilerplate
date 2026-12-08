package profiles

import (
	"context"
	"errors"
	"slices"
	"time"

	apperrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/storage"
)

var (
	ErrProfileNotFound = apperrors.NotFound("profile_not_found", "profile not found")
	ErrUnknownInterest = apperrors.BadRequest("invalid_interests", "unknown interest")
	ErrInvalidLocation = apperrors.BadRequest("invalid_location", "invalid coordinates")
)

type Service struct {
	repo   Repository
	signer *storage.URLSigner
	now    func() time.Time
}

func NewService(repo Repository, signer *storage.URLSigner) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) GetMine(ctx context.Context, userID string) (MyProfile, error) {
	p, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return MyProfile{}, ErrProfileNotFound
		}
		return MyProfile{}, err
	}
	prefs, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return MyProfile{}, err
	}
	interests, err := s.repo.InterestsByUsers(ctx, []string{userID})
	if err != nil {
		return MyProfile{}, err
	}
	photos, err := s.repo.PhotosByUsers(ctx, []string{userID})
	if err != nil {
		return MyProfile{}, err
	}

	now := s.now()
	out := MyProfile{
		UserID:           p.UserID,
		FirstName:        p.FirstName,
		Gender:           p.Gender,
		Bio:              p.Bio,
		JobTitle:         p.JobTitle,
		HeightCm:         p.HeightCm,
		RelationshipGoal: p.RelationshipGoal,
		City:             p.City,
		HasLocation:      p.Lat != nil,
		IsVisible:        p.IsVisible,
		ShowDistance:     p.ShowDistance,
		Interests:        nonNil(interests[userID]),
		Photos:           s.photoViews(photos[userID], now),
		Preferences:      prefs,
		Missing:          MissingFields(p),
	}
	if p.Birthdate != nil {
		b := p.Birthdate.Format(BirthdateLayout)
		age := Age(*p.Birthdate, now)
		out.Birthdate = &b
		out.Age = &age
	}
	out.IsComplete = len(out.Missing) == 0
	return out, nil
}

func (s *Service) UpdateMine(ctx context.Context, userID string, req UpdateProfileRequest) (MyProfile, error) {
	update, err := ValidateProfile(req, s.now())
	if err != nil {
		return MyProfile{}, err
	}
	if err := s.repo.UpdateProfile(ctx, userID, update); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (Preferences, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return Preferences{}, err
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return Preferences{}, err
	}
	return prefs, nil
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) SetInterests(ctx context.Context, userID string, ids []int) ([]Interest, error) {
	normalized, err := ValidateInterestIDs(ids)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetUserInterests(ctx, userID, normalized); err != nil {
		if errors.Is(err, ErrRepositoryUnknownInterst) {
			return nil, ErrUnknownInterest
		}
		return nil, err
	}
	byUser, err := s.repo.InterestsByUsers(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	return nonNil(byUser[userID]), nil
}

// UpdateLocation stores a coarse location: coordinates are snapped to the grid
// before reaching the database.
func (s *Service) UpdateLocation(ctx context.Context, userID string, lat, lng float64) error {
	if !geo.Valid(lat, lng) {
		return ErrInvalidLocation
	}
	sLat, sLng := geo.Snap(lat, lng)
	return s.repo.UpdateLocation(ctx, userID, &sLat, &sLng)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	return s.repo.UpdateLocation(ctx, userID, nil, nil)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, isVisible, showDistance bool) error {
	return s.repo.UpdatePrivacy(ctx, userID, isVisible, showDistance)
}

// IsComplete reports whether a user's profile is ready for discovery.
func (s *Service) IsComplete(ctx context.Context, userID string) (bool, error) {
	p, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return false, nil
		}
		return false, err
	}
	return len(MissingFields(p)) == 0, nil
}

// GetCard returns another user's public profile if the viewer may see it.
func (s *Service) GetCard(ctx context.Context, viewerID, targetID string) (Card, error) {
	if viewerID == targetID {
		return Card{}, ErrProfileNotFound
	}
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return Card{}, err
	}
	if !ok {
		return Card{}, ErrProfileNotFound
	}
	cards, err := s.Cards(ctx, viewerID, []string{targetID})
	if err != nil {
		return Card{}, err
	}
	card, found := cards[targetID]
	if !found {
		return Card{}, ErrProfileNotFound
	}
	return card, nil
}

// Cards hydrates public cards for many users in a constant number of queries
// (no N+1). Callers are responsible for access control.
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) (map[string]Card, error) {
	out := make(map[string]Card, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	ids := append(slices.Clone(userIDs), viewerID)
	profiles, err := s.repo.GetProfiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.InterestsByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.PhotosByUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	viewer := profiles[viewerID]
	viewerInterests := map[int]bool{}
	for _, i := range interests[viewerID] {
		viewerInterests[i.ID] = true
	}
	now := s.now()

	for _, id := range userIDs {
		p, ok := profiles[id]
		if !ok || p.Birthdate == nil || p.Gender == nil {
			continue
		}
		card := Card{
			UserID:           p.UserID,
			FirstName:        p.FirstName,
			Age:              Age(*p.Birthdate, now),
			Gender:           *p.Gender,
			Bio:              p.Bio,
			JobTitle:         p.JobTitle,
			HeightCm:         p.HeightCm,
			RelationshipGoal: p.RelationshipGoal,
			City:             p.City,
			Interests:        nonNil(interests[id]),
			SharedInterests:  []int{},
			Photos:           s.photoViews(photos[id], now),
		}
		for _, i := range card.Interests {
			if viewerInterests[i.ID] {
				card.SharedInterests = append(card.SharedInterests, i.ID)
			}
		}
		if p.ShowDistance && p.Lat != nil && viewer.Lat != nil {
			km := geo.DisplayKm(geo.DistanceKm(*viewer.Lat, *viewer.Lng, *p.Lat, *p.Lng))
			card.DistanceKm = &km
		}
		out[id] = card
	}
	return out, nil
}

// Summaries returns compact identities for many users (2 queries, no N+1).
// Callers are responsible for access control.
func (s *Service) Summaries(ctx context.Context, userIDs []string) (map[string]Summary, error) {
	out := make(map[string]Summary, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	profiles, err := s.repo.GetProfiles(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.PhotosByUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	now := s.now()
	for id, p := range profiles {
		sum := Summary{UserID: id, FirstName: p.FirstName}
		if p.Birthdate != nil {
			age := Age(*p.Birthdate, now)
			sum.Age = &age
		}
		if list := photos[id]; len(list) > 0 {
			url := s.signer.PhotoURL(list[0].ID, now)
			sum.PhotoURL = &url
		}
		out[id] = sum
	}
	return out, nil
}

func (s *Service) photoViews(stored []StoredPhoto, now time.Time) []Photo {
	out := make([]Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID, now), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
