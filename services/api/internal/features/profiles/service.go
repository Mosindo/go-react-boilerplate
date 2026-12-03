package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/geo"
)

// URLSigner turns a storage key into a short-lived URL.
type URLSigner interface {
	URL(key string) string
}

type Service struct {
	repo   Repository
	signer URLSigner
	now    func() time.Time
}

func NewService(repo Repository, signer URLSigner) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) Me(ctx context.Context, userID string) (Me, error) {
	own, err := s.repo.GetOwn(ctx, userID)
	if err != nil {
		return Me{}, err
	}
	stored, err := s.repo.ListPhotos(ctx, []string{userID})
	if err != nil {
		return Me{}, err
	}
	photos := s.signPhotos(stored)
	_ = s.repo.TouchActivity(ctx, userID)
	return Me{
		User:        own.Account,
		Profile:     own.Profile,
		Preferences: own.Preferences,
		Photos:      photos,
		IsComplete:  own.Profile != nil && own.Preferences != nil && len(photos) > 0,
	}, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, in ProfileInput) (Me, error) {
	firstName, err := NormalizeFirstName(in.FirstName)
	if err != nil {
		return Me{}, err
	}
	birthdate, err := ParseBirthdate(in.Birthdate, s.now().UTC())
	if err != nil {
		return Me{}, err
	}
	if !ValidGender(in.Gender) {
		return Me{}, ErrInvalidGender
	}
	bio, ok := NormalizeText(in.Bio, MaxBioRunes)
	if !ok {
		return Me{}, ErrBioTooLong
	}
	interests, err := NormalizeInterests(in.Interests)
	if err != nil {
		return Me{}, err
	}
	err = s.repo.UpsertProfile(ctx, userID, storedProfileUpdate{
		FirstName: firstName,
		Birthdate: birthdate,
		Gender:    in.Gender,
		Bio:       bio,
		Interests: interests,
	})
	if errors.Is(err, errUnknownInterests) {
		return Me{}, ErrUnknownInterest
	}
	if err != nil {
		return Me{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, in PreferencesInput) (Me, error) {
	prefs, err := NormalizePreferences(in)
	if err != nil {
		return Me{}, err
	}
	if err := s.repo.UpsertPreferences(ctx, userID, prefs); err != nil {
		return Me{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdateLocation(ctx context.Context, userID string, in LocationInput) (Me, error) {
	if in.Latitude == nil || in.Longitude == nil || !geo.ValidCoordinates(*in.Latitude, *in.Longitude) {
		return Me{}, ErrInvalidLocation
	}
	var city *string
	if normalized, ok := NormalizeText(in.City, MaxCityRunes); !ok {
		return Me{}, ErrInvalidLocation
	} else if normalized != "" {
		city = &normalized
	}
	lat := geo.RoundCoordinate(*in.Latitude)
	lng := geo.RoundCoordinate(*in.Longitude)
	if err := s.repo.UpdateLocation(ctx, userID, lat, lng, city); err != nil {
		return Me{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, in PrivacyInput) (Me, error) {
	if err := s.repo.UpdatePrivacy(ctx, userID, *in.IsDiscoverable, *in.ShowDistance); err != nil {
		return Me{}, err
	}
	return s.Me(ctx, userID)
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// View returns another member's public profile if the viewer may see it.
func (s *Service) View(ctx context.Context, viewerID, targetID string) (PublicProfile, error) {
	if viewerID == targetID {
		return PublicProfile{}, ErrNotFound
	}
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	if !ok {
		return PublicProfile{}, ErrNotFound
	}
	profiles, err := s.PublicProfiles(ctx, viewerID, []string{targetID})
	if err != nil {
		return PublicProfile{}, err
	}
	p, found := profiles[targetID]
	if !found {
		return PublicProfile{}, ErrNotFound
	}
	return p, nil
}

// PublicProfiles loads many public profiles in two queries (profiles +
// photos), so list endpoints never issue one query per item. Authorization
// is the caller's responsibility.
func (s *Service) PublicProfiles(ctx context.Context, viewerID string, ids []string) (map[string]PublicProfile, error) {
	out := make(map[string]PublicProfile, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.repo.GetPublic(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.ListPhotos(ctx, ids)
	if err != nil {
		return nil, err
	}
	byUser := make(map[string][]StoredPhoto, len(ids))
	for _, p := range photos {
		byUser[p.UserID] = append(byUser[p.UserID], p)
	}
	for _, row := range rows {
		var distance *int
		if row.DistanceKm != nil {
			d := geo.DisplayDistanceKm(*row.DistanceKm)
			distance = &d
		}
		out[row.ID] = PublicProfile{
			ID:         row.ID,
			FirstName:  row.FirstName,
			Age:        row.Age,
			Gender:     row.Gender,
			Bio:        row.Bio,
			City:       row.City,
			DistanceKm: distance,
			Interests:  zipInterests(row.InterestSlugs, row.InterestLabels),
			Photos:     s.signPhotos(byUser[row.ID]),
			IsDemo:     row.IsDemo,
		}
	}
	return out, nil
}

func (s *Service) signPhotos(stored []StoredPhoto) []Photo {
	photos := make([]Photo, 0, len(stored))
	for _, p := range stored {
		photos = append(photos, Photo{
			ID:       p.ID,
			URL:      s.signer.URL(p.StorageKey),
			Position: p.Position,
			Width:    p.Width,
			Height:   p.Height,
		})
	}
	return photos
}
