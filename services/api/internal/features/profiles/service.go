package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/media"
)

var ErrProfileHidden = errors.New("profile not available")

type Service struct {
	repo   Repository
	signer *media.Signer
	now    func() time.Time
}

func NewService(repo Repository, signer *media.Signer) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) Me(ctx context.Context, userID string) (OwnProfile, error) {
	if err := s.repo.Ensure(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	stored, err := s.repo.GetOwn(ctx, userID)
	if err != nil {
		return OwnProfile{}, err
	}
	photos, err := s.repo.ListPhotos(ctx, []string{userID})
	if err != nil {
		return OwnProfile{}, err
	}
	interests, err := s.repo.ListOwnInterests(ctx, userID)
	if err != nil {
		return OwnProfile{}, err
	}

	out := OwnProfile{
		UserID:      userID,
		FirstName:   stored.FirstName,
		Gender:      stored.Gender,
		Bio:         stored.Bio,
		JobTitle:    stored.JobTitle,
		City:        stored.City,
		HasLocation: stored.HasLocation,
		Interests:   interests,
		Photos:      s.signPhotos(photos),
		Preferences: stored.Preferences,
		Settings:    Settings{Discoverable: stored.Discoverable, ShowDistance: stored.ShowDistance},
	}
	if stored.Birthdate != nil {
		formatted := stored.Birthdate.Format("2006-01-02")
		age := AgeAt(*stored.Birthdate, s.now())
		out.Birthdate = &formatted
		out.Age = &age
	}
	out.Missing = missingFields(stored, len(photos))
	out.Complete = len(out.Missing) == 0
	return out, nil
}

// IsComplete reports whether the user may use discovery and be shown to others.
func (s *Service) IsComplete(ctx context.Context, userID string) (bool, error) {
	if err := s.repo.Ensure(ctx, userID); err != nil {
		return false, err
	}
	stored, err := s.repo.GetOwn(ctx, userID)
	if err != nil {
		return false, err
	}
	photos, err := s.repo.ListPhotos(ctx, []string{userID})
	if err != nil {
		return false, err
	}
	return len(missingFields(stored, len(photos))) == 0, nil
}

func (s *Service) Update(ctx context.Context, userID string, req UpdateProfileRequest) (OwnProfile, error) {
	patch, err := ValidatePatch(req, s.now())
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.Ensure(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.ApplyPatch(ctx, userID, patch); err != nil {
		return OwnProfile{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) SetLocation(ctx context.Context, userID string, req UpdateLocationRequest) (OwnProfile, error) {
	lat, lng, err := ValidateLocation(*req.Latitude, *req.Longitude)
	if err != nil {
		return OwnProfile{}, err
	}
	var city *string
	if req.City != nil {
		cleaned, err := cleanText(*req.City, maxCityLen, false)
		if err != nil {
			return OwnProfile{}, err
		}
		city = &cleaned
	}
	if err := s.repo.Ensure(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.SetLocation(ctx, userID, lat, lng, city); err != nil {
		return OwnProfile{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) (OwnProfile, error) {
	if err := s.repo.Ensure(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.ClearLocation(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (OwnProfile, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.Ensure(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return OwnProfile{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdateSettings(ctx context.Context, userID string, req UpdateSettingsRequest) (OwnProfile, error) {
	if err := s.repo.Ensure(ctx, userID); err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.UpdateSettings(ctx, userID, Settings{Discoverable: *req.Discoverable, ShowDistance: *req.ShowDistance}); err != nil {
		return OwnProfile{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.Catalog(ctx)
}

func (s *Service) Public(ctx context.Context, viewerID, targetID string) (Card, error) {
	if viewerID == targetID {
		return Card{}, ErrProfileHidden
	}
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return Card{}, err
	}
	if !ok {
		return Card{}, ErrProfileHidden
	}
	cards, err := s.Cards(ctx, viewerID, []string{targetID})
	if err != nil {
		return Card{}, err
	}
	if len(cards) == 0 {
		return Card{}, ErrProfileHidden
	}
	return cards[0], nil
}

// Cards builds public cards for userIDs in the given order with a constant
// number of queries (no N+1). Callers are responsible for authorisation.
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error) {
	if len(userIDs) == 0 {
		return []Card{}, nil
	}
	rows, interests, err := s.repo.LoadCards(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.ListPhotos(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	byID := make(map[string]*Card, len(rows))
	for _, r := range rows {
		byID[r.UserID] = &Card{
			UserID: r.UserID, FirstName: r.FirstName, Age: r.Age, Gender: r.Gender, Bio: r.Bio,
			JobTitle: r.JobTitle, City: r.City, DistanceKm: r.DistanceKm, RecentlyActive: r.RecentlyActive,
			IsDemo: r.IsDemo, Interests: []CardInterest{}, Photos: []Photo{},
		}
	}
	for _, i := range interests {
		if c, ok := byID[i.UserID]; ok {
			c.Interests = append(c.Interests, i.CardInterest)
		}
	}
	for _, p := range photos {
		if c, ok := byID[p.UserID]; ok {
			c.Photos = append(c.Photos, s.signPhoto(p))
		}
	}
	out := make([]Card, 0, len(userIDs))
	for _, id := range userIDs {
		if c, ok := byID[id]; ok {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (s *Service) signPhotos(photos []storedPhoto) []Photo {
	out := make([]Photo, 0, len(photos))
	for _, p := range photos {
		out = append(out, s.signPhoto(p))
	}
	return out
}

func (s *Service) signPhoto(p storedPhoto) Photo {
	return Photo{ID: p.ID, URL: s.signer.URL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height}
}
