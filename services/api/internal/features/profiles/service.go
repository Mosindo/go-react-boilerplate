package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/media"
)

type Service struct {
	repo   Repository
	signer *media.Signer
	now    func() time.Time
}

func NewService(repo Repository, signer *media.Signer) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) GetOwnProfile(ctx context.Context, userID string) (OwnProfile, error) {
	stored, err := s.repo.GetOwnProfile(ctx, userID)
	if err != nil {
		return OwnProfile{}, err
	}
	photos, err := s.repo.PhotosByUsers(ctx, []string{userID})
	if err != nil {
		return OwnProfile{}, err
	}
	interests, err := s.repo.InterestsByUsers(ctx, []string{userID})
	if err != nil {
		return OwnProfile{}, err
	}
	out := OwnProfile{
		UserID:      stored.UserID,
		FirstName:   stored.FirstName,
		Birthdate:   stored.Birthdate.Format(birthdateLayout),
		Age:         AgeOn(stored.Birthdate, s.now()),
		Gender:      stored.Gender,
		Bio:         stored.Bio,
		JobTitle:    stored.JobTitle,
		City:        stored.City,
		HasLocation: stored.HasLocation,
		Privacy:     Privacy{IsVisible: stored.IsVisible, ShowDistance: stored.ShowDistance},
		Interests:   nonNil(interests[userID]),
		Photos:      s.signPhotos(photos[userID]),
		UpdatedAt:   stored.UpdatedAt,
	}
	if stored.Preferences != nil {
		out.Preferences = *stored.Preferences
	}
	out.IsComplete = stored.Preferences != nil && len(out.Photos) > 0
	return out, nil
}

func (s *Service) UpsertProfile(ctx context.Context, userID string, req UpsertProfileRequest) (OwnProfile, error) {
	in, err := ValidateProfile(req, s.now())
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.UpsertProfile(ctx, userID, in); err != nil {
		if errors.Is(err, errRepoBirthdateLocked) {
			return OwnProfile{}, ErrBirthdateLocked
		}
		return OwnProfile{}, err
	}
	return s.GetOwnProfile(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (OwnProfile, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return OwnProfile{}, err
	}
	if _, err := s.repo.GetOwnProfile(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwnProfile(ctx, userID)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, req UpdatePrivacyRequest) (OwnProfile, error) {
	if err := s.repo.UpdatePrivacy(ctx, userID, Privacy{IsVisible: *req.IsVisible, ShowDistance: *req.ShowDistance}); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwnProfile(ctx, userID)
}

func (s *Service) UpdateLocation(ctx context.Context, userID string, req UpdateLocationRequest) (OwnProfile, error) {
	lat, lng, err := RoundCoordinates(*req.Latitude, *req.Longitude)
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.UpdateLocation(ctx, userID, &lat, &lng); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwnProfile(ctx, userID)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) (OwnProfile, error) {
	if err := s.repo.UpdateLocation(ctx, userID, nil, nil); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwnProfile(ctx, userID)
}

// GetCard returns someone else's public profile if the viewer may see it.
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
	if len(cards) == 0 {
		return Card{}, ErrProfileNotFound
	}
	return cards[0], nil
}

// Cards loads public cards for userIDs, preserving the input order. Photos
// and interests are batch-loaded (no N+1). Authorization is the caller's job.
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error) {
	stored, err := s.repo.CardsByIDs(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.PhotosByUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.InterestsByUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]StoredCard, len(stored))
	for _, c := range stored {
		byID[c.UserID] = c
	}
	now := s.now()
	out := make([]Card, 0, len(userIDs))
	for _, id := range userIDs {
		c, ok := byID[id]
		if !ok {
			continue
		}
		card := Card{
			UserID:    c.UserID,
			FirstName: c.FirstName,
			Age:       AgeOn(c.Birthdate, now),
			Gender:    c.Gender,
			Bio:       c.Bio,
			JobTitle:  c.JobTitle,
			City:      c.City,
			Interests: nonNil(interests[id]),
			Photos:    s.signPhotos(photos[id]),
			IsDemo:    c.IsDemo,
		}
		if c.ShowDistance && c.DistanceKm != nil {
			d := ApproximateDistance(*c.DistanceKm + PairJitterKm(viewerID, c.UserID))
			card.DistanceKm = &d
		}
		out = append(out, card)
	}
	return out, nil
}

// PrimaryPhotoURL signs the URL of a storage key (used by list views).
func (s *Service) PhotoURL(storageKey string) string {
	return s.signer.URL(storageKey)
}

func (s *Service) signPhotos(photos []Photo) []Photo {
	out := make([]Photo, 0, len(photos))
	for _, p := range photos {
		p.URL = s.signer.URL(p.StorageKey)
		out = append(out, p)
	}
	return out
}

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}
