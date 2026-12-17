package profiles

import (
	"context"
	"errors"
	"net/http"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/storage"
)

var (
	ErrProfileNotFound    = httpx.NewError(http.StatusNotFound, "profile_not_found", "profile not found")
	ErrProfileRequired    = httpx.NewError(http.StatusConflict, "profile_required", "create your profile first")
	ErrBirthdateImmutable = httpx.NewError(http.StatusConflict, "birthdate_locked", "birthdate cannot be changed once set")
	ErrInvalidInterest    = httpx.NewError(http.StatusBadRequest, "validation_error", "one or more interests are unknown")
)

type Service struct {
	repo   Repository
	signer *storage.Signer
	now    func() time.Time
}

func NewService(repo Repository, signer *storage.Signer) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) Me(ctx context.Context, userID string) (MeResponse, error) {
	own, err := s.repo.GetOwn(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return MeResponse{}, httpx.ErrUnauthorized
		}
		return MeResponse{}, err
	}
	resp := MeResponse{
		Profile:     own.Profile,
		Preferences: own.Preferences,
		Photos:      s.photos(own.Photos),
		IsDemo:      own.IsDemo,
	}
	if own.Profile != nil && own.BirthdateAt != nil {
		own.Profile.Age = AgeOn(*own.BirthdateAt, s.now())
	}
	resp.Completion = Completion{
		HasProfile:     own.Profile != nil,
		HasPhoto:       len(own.Photos) > 0,
		HasLocation:    own.Profile != nil && own.Profile.HasLocation,
		HasPreferences: own.Preferences != nil,
	}
	resp.Completion.IsComplete = resp.Completion.HasProfile && resp.Completion.HasPhoto &&
		resp.Completion.HasLocation && resp.Completion.HasPreferences
	return resp, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (MeResponse, error) {
	in, err := ValidateProfile(req, s.now())
	if err != nil {
		return MeResponse{}, err
	}
	if err := s.repo.UpsertProfile(ctx, userID, in); err != nil {
		switch {
		case errors.Is(err, ErrBirthdateLocked):
			return MeResponse{}, ErrBirthdateImmutable
		case errors.Is(err, ErrUnknownInterest):
			return MeResponse{}, ErrInvalidInterest
		}
		return MeResponse{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdateLocation(ctx context.Context, userID string, req UpdateLocationRequest) (MeResponse, error) {
	lat, lng, err := CoarsenCoordinates(*req.Latitude, *req.Longitude)
	if err != nil {
		return MeResponse{}, err
	}
	var city *string
	if req.City != nil {
		cleaned := cleanText(*req.City, true)
		if len([]rune(cleaned)) > MaxCityRunes {
			return MeResponse{}, invalid("city must be at most 80 characters")
		}
		city = &cleaned
	}
	if err := s.repo.UpdateLocation(ctx, userID, lat, lng, city); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return MeResponse{}, ErrProfileRequired
		}
		return MeResponse{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (MeResponse, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return MeResponse{}, err
	}
	if err := s.repo.UpsertPreferences(ctx, userID, prefs); err != nil {
		return MeResponse{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, req UpdatePrivacyRequest) (MeResponse, error) {
	if err := s.repo.UpdatePrivacy(ctx, userID, req.Discoverable, req.ShowDistance); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return MeResponse{}, ErrProfileRequired
		}
		return MeResponse{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// View returns a single profile if the viewer is allowed to see it. Hidden
// and blocked profiles are reported as not found (no information leak).
func (s *Service) View(ctx context.Context, viewerID, targetID string) (PublicProfile, error) {
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	if !ok {
		return PublicProfile{}, ErrProfileNotFound
	}
	list, err := s.Hydrate(ctx, viewerID, []string{targetID})
	if err != nil {
		return PublicProfile{}, err
	}
	if len(list) == 0 {
		return PublicProfile{}, ErrProfileNotFound
	}
	return list[0], nil
}

// Hydrate loads full public profiles for ids, preserving the input order.
// It runs a constant number of queries regardless of len(ids).
func (s *Service) Hydrate(ctx context.Context, viewerID string, ids []string) ([]PublicProfile, error) {
	rows, err := s.repo.LoadPublic(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.LoadPhotos(ctx, ids, false)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.LoadInterests(ctx, ids)
	if err != nil {
		return nil, err
	}

	photosByUser := map[string][]Photo{}
	for _, p := range photos {
		photosByUser[p.UserID] = append(photosByUser[p.UserID], s.photo(p))
	}
	byID := map[string]PublicProfile{}
	now := s.now()
	for _, row := range rows {
		profile := PublicProfile{
			ID:               row.ID,
			FirstName:        row.FirstName,
			Age:              AgeOn(row.Birthdate, now),
			Gender:           row.Gender,
			Bio:              row.Bio,
			JobTitle:         row.JobTitle,
			HeightCm:         row.HeightCm,
			RelationshipGoal: row.RelationshipGoal,
			City:             row.City,
			Photos:           photosByUser[row.ID],
			Interests:        interests[row.ID],
			IsDemo:           row.IsDemo,
		}
		if row.DistanceKm != nil && row.ID != viewerID {
			d := ApproximateDistanceKm(*row.DistanceKm)
			profile.DistanceKm = &d
		}
		if profile.Photos == nil {
			profile.Photos = []Photo{}
		}
		if profile.Interests == nil {
			profile.Interests = []Interest{}
		}
		byID[row.ID] = profile
	}

	out := make([]PublicProfile, 0, len(ids))
	for _, id := range ids {
		if p, ok := byID[id]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// Summaries loads compact cards (name, age, main photo) for list screens.
func (s *Service) Summaries(ctx context.Context, viewerID string, ids []string) (map[string]Summary, error) {
	out := map[string]Summary{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.repo.LoadPublic(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.LoadPhotos(ctx, ids, true)
	if err != nil {
		return nil, err
	}
	main := map[string]Photo{}
	for _, p := range photos {
		main[p.UserID] = s.photo(p)
	}
	now := s.now()
	for _, row := range rows {
		summary := Summary{ID: row.ID, FirstName: row.FirstName, Age: AgeOn(row.Birthdate, now), IsDemo: row.IsDemo, City: row.City}
		if p, ok := main[row.ID]; ok {
			summary.Photo = &p
		}
		out[row.ID] = summary
	}
	return out, nil
}

func (s *Service) photos(stored []StoredPhoto) []Photo {
	out := make([]Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, s.photo(p))
	}
	return out
}

func (s *Service) photo(p StoredPhoto) Photo {
	return Photo{ID: p.ID, URL: s.signer.URL(p.StorageKey), Width: p.Width, Height: p.Height, Position: p.Position}
}
