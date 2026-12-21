package profiles

import (
	"context"
	"errors"
	"slices"
	"time"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/media"
)

var (
	ErrProfileNotFound = apperr.NotFound("profile_not_found", "profile not found")
	ErrProfileRequired = apperr.Conflict("profile_required", "create your profile first")
	ErrUnknownInterest = apperr.Validation("invalid_interest", "unknown interest")
	ErrInvalidLocation = apperr.Validation("invalid_location", "invalid coordinates")
)

type Service struct {
	repo   Repository
	signer *media.Signer
	now    func() time.Time
}

func NewService(repo Repository, signer *media.Signer) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) GetOwn(ctx context.Context, userID string) (OwnProfile, error) {
	p, prefs, err := s.repo.GetOwn(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return OwnProfile{}, ErrProfileNotFound
		}
		return OwnProfile{}, err
	}
	photos, err := s.repo.PhotosByUser(ctx, []string{userID})
	if err != nil {
		return OwnProfile{}, err
	}
	interests, err := s.repo.InterestsByUser(ctx, []string{userID})
	if err != nil {
		return OwnProfile{}, err
	}
	signed := s.signPhotos(photos[userID])
	return OwnProfile{
		UserID:           p.UserID,
		FirstName:        p.FirstName,
		Birthdate:        p.Birthdate.Format(birthdateLayout),
		Age:              Age(p.Birthdate, s.now()),
		Gender:           p.Gender,
		Bio:              p.Bio,
		JobTitle:         p.JobTitle,
		RelationshipGoal: p.RelationshipGoal,
		City:             p.City,
		HasLocation:      p.HasLocation,
		IsVisible:        p.IsVisible,
		UnderReview:      p.UnderReview,
		ShowDistance:     p.ShowDistance,
		Interests:        nonNil(interests[userID]),
		Photos:           signed,
		Preferences:      prefs,
		Complete:         len(signed) > 0,
	}, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertProfileRequest) (OwnProfile, error) {
	fields, err := ValidateProfile(req, s.now())
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.Upsert(ctx, userID, fields, DefaultPreferences(Age(fields.Birthdate, s.now()))); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req PreferencesRequest) (OwnProfile, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.mapMissing(s.repo.UpdatePreferences(ctx, userID, prefs)); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

// UpdateLocation stores a coarse (~1 km) position. Exact coordinates sent by
// the device are discarded after rounding.
func (s *Service) UpdateLocation(ctx context.Context, userID string, lat, lon float64, city *string) (OwnProfile, error) {
	if !geo.ValidCoordinates(lat, lon) {
		return OwnProfile{}, ErrInvalidLocation
	}
	if city != nil {
		cleaned, err := cleanText(*city, maxCityLen, false, "city")
		if err != nil {
			return OwnProfile{}, err
		}
		city = &cleaned
	}
	if err := s.mapMissing(s.repo.UpdateLocation(ctx, userID, geo.RoundCoordinate(lat), geo.RoundCoordinate(lon), city)); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) (OwnProfile, error) {
	if err := s.mapMissing(s.repo.ClearLocation(ctx, userID)); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

func (s *Service) ReplaceInterests(ctx context.Context, userID string, slugs []string) (OwnProfile, error) {
	cleaned, err := ValidateInterestSlugs(slugs)
	if err != nil {
		return OwnProfile{}, err
	}
	err = s.repo.ReplaceInterests(ctx, userID, cleaned)
	if errors.Is(err, errUnknownInterest) {
		return OwnProfile{}, ErrUnknownInterest
	}
	if err := s.mapMissing(err); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

func (s *Service) UpdateSettings(ctx context.Context, userID string, isVisible, showDistance bool) (OwnProfile, error) {
	if err := s.mapMissing(s.repo.UpdateSettings(ctx, userID, isVisible, showDistance)); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

// GetPublic returns target's profile if viewer is allowed to see it: no block
// in either direction, target has a complete profile, and target is either
// visible in discovery or matched with the viewer.
func (s *Service) GetPublic(ctx context.Context, viewerID, targetID string) (PublicProfile, error) {
	stored, err := s.repo.GetPublic(ctx, viewerID, targetID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return PublicProfile{}, ErrProfileNotFound
		}
		return PublicProfile{}, err
	}
	isSelf := viewerID == targetID
	if !isSelf && (!stored.IsVisible || stored.UnderReview) && stored.MatchID == nil {
		return PublicProfile{}, ErrProfileNotFound
	}

	profile := PublicProfile{
		UserID:           stored.UserID,
		FirstName:        stored.FirstName,
		Age:              Age(stored.Birthdate, s.now()),
		Gender:           stored.Gender,
		Bio:              stored.Bio,
		JobTitle:         stored.JobTitle,
		RelationshipGoal: stored.RelationshipGoal,
		City:             stored.City,
		IsDemo:           stored.IsDemo,
		MatchID:          stored.MatchID,
	}
	if stored.DistanceKm != nil && stored.ShowDistance && !isSelf {
		d := geo.ApproximateDistanceKm(*stored.DistanceKm)
		profile.DistanceKm = &d
	}
	cards := []PublicProfile{profile}
	if err := s.Enrich(ctx, viewerID, cards); err != nil {
		return PublicProfile{}, err
	}
	if len(cards[0].Photos) == 0 && !isSelf {
		return PublicProfile{}, ErrProfileNotFound
	}
	return cards[0], nil
}

// Enrich fills photos (signed URLs), interests and shared interests of
// profile cards with two batched queries. Used by discovery and likes.
func (s *Service) Enrich(ctx context.Context, viewerID string, cards []PublicProfile) error {
	ids := make([]string, 0, len(cards)+1)
	ids = append(ids, viewerID)
	for _, c := range cards {
		ids = append(ids, c.UserID)
	}
	photos, err := s.repo.PhotosByUser(ctx, ids[1:])
	if err != nil {
		return err
	}
	interests, err := s.repo.InterestsByUser(ctx, ids)
	if err != nil {
		return err
	}
	mine := make([]string, 0, len(interests[viewerID]))
	for _, i := range interests[viewerID] {
		mine = append(mine, i.Slug)
	}
	for idx := range cards {
		c := &cards[idx]
		c.Photos = s.signPhotos(photos[c.UserID])
		c.Interests = nonNil(interests[c.UserID])
		c.SharedInterests = []string{}
		if c.UserID == viewerID {
			continue
		}
		for _, i := range c.Interests {
			if slices.Contains(mine, i.Slug) {
				c.SharedInterests = append(c.SharedInterests, i.Slug)
			}
		}
	}
	return nil
}

// TouchActive records activity (used for ranking "recently active").
func (s *Service) TouchActive(ctx context.Context, userID string) error {
	return s.repo.TouchActive(ctx, userID)
}

func (s *Service) signPhotos(stored []storedPhoto) []Photo {
	out := make([]Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out
}

func (s *Service) mapMissing(err error) error {
	if errors.Is(err, errRepoNotFound) {
		return ErrProfileRequired
	}
	return err
}

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}
