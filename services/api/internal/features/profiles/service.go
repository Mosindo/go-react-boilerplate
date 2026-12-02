package profiles

import (
	"context"
	"errors"
	"sync"
	"time"

	"example.com/api/internal/platform/apperr"
)

var (
	ErrProfileNotFound = apperr.NotFound("profile_not_found", "Profil introuvable.")
	ErrProfileRequired = apperr.Conflict("profile_required", "Complétez d'abord votre profil.")
)

const recentlyActiveWindow = 24 * time.Hour

// PhotoURLSigner produces the signed URL a viewer uses to download a photo.
type PhotoURLSigner interface {
	PhotoURL(photoID string) string
}

type Service struct {
	repo   Repository
	signer PhotoURLSigner
	now    func() time.Time

	catalogMu sync.RWMutex
	catalog   map[int]Interest
}

func NewService(repo Repository, signer PhotoURLSigner) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) interestCatalog(ctx context.Context) (map[int]Interest, error) {
	s.catalogMu.RLock()
	if s.catalog != nil {
		defer s.catalogMu.RUnlock()
		return s.catalog, nil
	}
	s.catalogMu.RUnlock()

	list, err := s.repo.ListInterests(ctx)
	if err != nil {
		return nil, err
	}
	catalog := make(map[int]Interest, len(list))
	for _, i := range list {
		catalog[i.ID] = i
	}
	s.catalogMu.Lock()
	s.catalog = catalog
	s.catalogMu.Unlock()
	return catalog, nil
}

func (s *Service) GetMine(ctx context.Context, userID string) (MyProfile, error) {
	stored, err := s.repo.GetOwnProfile(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return MyProfile{}, ErrProfileNotFound
		}
		return MyProfile{}, err
	}
	photos, err := s.repo.PhotosByUser(ctx, []string{userID})
	if err != nil {
		return MyProfile{}, err
	}
	interests, err := s.repo.InterestsByUser(ctx, []string{userID})
	if err != nil {
		return MyProfile{}, err
	}
	out := MyProfile{
		UserID:       stored.UserID,
		FirstName:    stored.FirstName,
		Birthdate:    stored.Birthdate.Format("2006-01-02"),
		Age:          AgeOn(stored.Birthdate, s.now()),
		Gender:       stored.Gender,
		Bio:          stored.Bio,
		City:         stored.City,
		HasLocation:  stored.HasLocation,
		IsVisible:    stored.IsVisible,
		ShowDistance: stored.ShowDistance,
		Interests:    nonNilInterests(interests[userID]),
		Photos:       s.photoViews(photos[userID]),
	}
	if stored.HasPreferences {
		prefs := stored.Preferences
		out.Preferences = &prefs
	}
	return out, nil
}

func (s *Service) UpdateMine(ctx context.Context, userID string, req UpdateProfileRequest) (MyProfile, error) {
	input, err := ValidateProfile(req, s.now())
	if err != nil {
		return MyProfile{}, err
	}
	catalog, err := s.interestCatalog(ctx)
	if err != nil {
		return MyProfile{}, err
	}
	for _, id := range input.InterestIDs {
		if _, ok := catalog[id]; !ok {
			return MyProfile{}, ErrUnknownInterest
		}
	}
	if err := s.repo.UpsertProfile(ctx, userID, input); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (MyProfile, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return MyProfile{}, err
	}
	if _, err := s.repo.GetOwnProfile(ctx, userID); err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return MyProfile{}, ErrProfileRequired
		}
		return MyProfile{}, err
	}
	if err := s.repo.UpsertPreferences(ctx, userID, prefs); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdateLocation(ctx context.Context, userID string, lat, lng float64) error {
	rLat, rLng, err := RoundCoordinates(lat, lng)
	if err != nil {
		return err
	}
	if err := s.repo.SetLocation(ctx, userID, &rLat, &rLng); err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrProfileRequired
		}
		return err
	}
	return nil
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	if err := s.repo.SetLocation(ctx, userID, nil, nil); err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrProfileRequired
		}
		return err
	}
	return nil
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, req UpdatePrivacyRequest) (MyProfile, error) {
	if err := s.repo.SetPrivacy(ctx, userID, req.IsVisible, req.ShowDistance); err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return MyProfile{}, ErrProfileRequired
		}
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

// GetPublic returns target's public profile if viewer is allowed to see it. Unauthorized
// access is reported as "not found" so blocks are not disclosed.
func (s *Service) GetPublic(ctx context.Context, viewerID, targetID string) (PublicProfile, error) {
	if viewerID != targetID {
		ok, err := s.repo.CanView(ctx, viewerID, targetID)
		if err != nil {
			return PublicProfile{}, err
		}
		if !ok {
			return PublicProfile{}, ErrProfileNotFound
		}
	}
	cards, err := s.Cards(ctx, viewerID, []string{targetID})
	if err != nil {
		return PublicProfile{}, err
	}
	if len(cards) == 0 {
		return PublicProfile{}, ErrProfileNotFound
	}
	return cards[0], nil
}

// Cards loads public profiles for userIDs (in the given order) with three queries in
// total, whatever the number of profiles: no N+1. Authorization is the caller's job.
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) ([]PublicProfile, error) {
	if len(userIDs) == 0 {
		return []PublicProfile{}, nil
	}
	stored, err := s.repo.LoadProfiles(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.PhotosByUser(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.InterestsByUser(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]StoredProfile, len(stored))
	for _, p := range stored {
		byID[p.UserID] = p
	}
	now := s.now()
	out := make([]PublicProfile, 0, len(userIDs))
	for _, id := range userIDs {
		p, ok := byID[id]
		if !ok {
			continue
		}
		card := PublicProfile{
			UserID:         p.UserID,
			FirstName:      p.FirstName,
			Age:            AgeOn(p.Birthdate, now),
			Gender:         p.Gender,
			Bio:            p.Bio,
			City:           p.City,
			RecentlyActive: now.Sub(p.LastActiveAt) < recentlyActiveWindow,
			IsDemo:         p.IsDemo,
			Interests:      nonNilInterests(interests[id]),
			Photos:         s.photoViews(photos[id]),
		}
		if p.DistanceKm != nil {
			d := DisplayDistance(*p.DistanceKm)
			card.DistanceKm = &d
		}
		out = append(out, card)
	}
	return out, nil
}

func (s *Service) photoViews(stored []StoredPhoto) []Photo {
	out := make([]Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out
}

func nonNilInterests(list []Interest) []Interest {
	if list == nil {
		return []Interest{}
	}
	return list
}
