package profiles

import (
	"context"
	"errors"

	"example.com/api/internal/platform/media"
)

var (
	ErrProfileNotFound = errors.New("profile not found")
	ErrUnknownInterest = errors.New("unknown interest")
	ErrNotVisible      = errors.New("profile not available")
)

type Service struct {
	repo   Repository
	signer *media.Signer
}

func NewService(repo Repository, signer *media.Signer) *Service {
	return &Service{repo: repo, signer: signer}
}

// GetMine returns the caller's own profile (with birthdate) and preferences.
func (s *Service) GetMine(ctx context.Context, userID string) (MyProfileResponse, error) {
	prefs, _, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}
	stored, err := s.repo.GetProfile(ctx, userID)
	if errors.Is(err, ErrRepoNotFound) {
		return MyProfileResponse{Profile: nil, Preferences: prefs, Complete: false}, nil
	}
	if err != nil {
		return MyProfileResponse{}, err
	}

	photos, err := s.repo.LoadPhotos(ctx, []string{userID})
	if err != nil {
		return MyProfileResponse{}, err
	}
	interests, err := s.repo.LoadInterests(ctx, []string{userID})
	if err != nil {
		return MyProfileResponse{}, err
	}

	own := &OwnProfile{
		FirstName:        stored.FirstName,
		Birthdate:        stored.Birthdate.Format("2006-01-02"),
		Age:              AgeOn(stored.Birthdate, now()),
		Gender:           stored.Gender,
		Bio:              stored.Bio,
		Occupation:       stored.Occupation,
		RelationshipGoal: stored.RelationshipGoal,
		City:             stored.City,
		HasLocation:      stored.HasLocation,
		Photos:           s.photoViews(photos),
		Interests:        nonNilInterests(interests[userID]),
	}
	return MyProfileResponse{Profile: own, Preferences: prefs, Complete: len(own.Photos) > 0}, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertProfileRequest) (MyProfileResponse, error) {
	in, err := ValidateProfile(req, now())
	if err != nil {
		return MyProfileResponse{}, err
	}
	if err := s.repo.UpsertProfile(ctx, userID, in); err != nil {
		if errors.Is(err, ErrRepoUnknownInterest) {
			return MyProfileResponse{}, ErrUnknownInterest
		}
		return MyProfileResponse{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) SetLocation(ctx context.Context, userID string, lat, lng float64) error {
	rlat, rlng, err := CoarsenCoordinates(lat, lng)
	if err != nil {
		return err
	}
	if err := s.repo.SetLocation(ctx, userID, &rlat, &rlng); err != nil {
		if errors.Is(err, ErrRepoNotFound) {
			return ErrProfileNotFound
		}
		return err
	}
	return nil
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	err := s.repo.SetLocation(ctx, userID, nil, nil)
	if errors.Is(err, ErrRepoNotFound) {
		return ErrProfileNotFound
	}
	return err
}

func (s *Service) SavePreferences(ctx context.Context, userID string, req PreferencesRequest) (Preferences, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return Preferences{}, err
	}
	if err := s.repo.SavePreferences(ctx, userID, prefs); err != nil {
		return Preferences{}, err
	}
	return prefs, nil
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// View returns another member's card if the viewer may see it.
func (s *Service) View(ctx context.Context, viewerID, targetID string) (Card, error) {
	if viewerID == targetID {
		return Card{}, ErrNotVisible
	}
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return Card{}, err
	}
	if !ok {
		return Card{}, ErrNotVisible
	}
	cards, err := s.LoadCards(ctx, viewerID, []string{targetID})
	if err != nil {
		return Card{}, err
	}
	card, found := cards[targetID]
	if !found {
		return Card{}, ErrNotVisible
	}
	return card, nil
}

// LoadCards builds public cards for many users with a constant number of
// queries (no N+1). Authorisation is the caller's responsibility.
func (s *Service) LoadCards(ctx context.Context, viewerID string, userIDs []string) (map[string]Card, error) {
	out := make(map[string]Card, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := s.repo.LoadCards(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.LoadPhotos(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.LoadInterests(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	photosByUser := make(map[string][]storedPhoto, len(userIDs))
	for _, p := range photos {
		photosByUser[p.UserID] = append(photosByUser[p.UserID], p)
	}

	current := now()
	for _, row := range rows {
		card := Card{
			UserID:           row.UserID,
			FirstName:        row.FirstName,
			Age:              AgeOn(row.Birthdate, current),
			Gender:           row.Gender,
			Bio:              row.Bio,
			Occupation:       row.Occupation,
			RelationshipGoal: row.RelationshipGoal,
			City:             row.City,
			Photos:           s.photoViews(photosByUser[row.UserID]),
			Interests:        nonNilInterests(interests[row.UserID]),
		}
		if row.DistanceKm != nil {
			d := ApproximateDistanceKm(*row.DistanceKm)
			card.DistanceKm = &d
		}
		out[row.UserID] = card
	}
	return out, nil
}

func (s *Service) photoViews(photos []storedPhoto) []PhotoView {
	views := make([]PhotoView, 0, len(photos))
	for _, p := range photos {
		views = append(views, PhotoView{
			ID:       p.ID,
			URL:      s.signer.PhotoURL(p.ID),
			Width:    p.Width,
			Height:   p.Height,
			Position: p.Position,
		})
	}
	return views
}

func nonNilInterests(in []Interest) []Interest {
	if in == nil {
		return []Interest{}
	}
	return in
}
