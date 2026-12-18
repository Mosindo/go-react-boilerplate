package profiles

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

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

func (s *Service) GetMine(ctx context.Context, userID string) (MyProfile, error) {
	p, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return MyProfile{}, err
	}
	interests, err := s.repo.InterestsByUser(ctx, []string{userID})
	if err != nil {
		return MyProfile{}, err
	}
	photos, err := s.repo.PhotosByUser(ctx, []string{userID})
	if err != nil {
		return MyProfile{}, err
	}
	now := s.now()
	mine := MyProfile{
		UserID:       p.UserID,
		FirstName:    p.FirstName,
		Birthdate:    p.Birthdate.Format("2006-01-02"),
		Age:          AgeAt(p.Birthdate, now),
		Gender:       p.Gender,
		Bio:          p.Bio,
		JobTitle:     p.JobTitle,
		City:         p.City,
		HasLocation:  p.HasLocation,
		IsVisible:    p.IsVisible,
		ShowDistance: p.ShowDistance,
		Interests:    nonNilInterests(interests[userID]),
		Photos:       s.signPhotos(photos[userID], now),
		Preferences:  p.Preferences,
		UpdatedAt:    p.UpdatedAt,
	}
	mine.IsComplete = len(mine.Photos) > 0
	return mine, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, in UpsertProfileInput) (MyProfile, error) {
	rec, err := normalizeProfile(in, s.now())
	if err != nil {
		return MyProfile{}, err
	}
	if err := s.repo.UpsertProfile(ctx, userID, rec); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, in PreferencesInput) (MyProfile, error) {
	prefs, err := normalizePreferences(in)
	if err != nil {
		return MyProfile{}, err
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, in PrivacyInput) (MyProfile, error) {
	if err := s.repo.UpdatePrivacy(ctx, userID, *in.IsVisible, *in.ShowDistance); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) SetLocation(ctx context.Context, userID string, in LocationInput) (MyProfile, error) {
	if err := validateCoordinates(*in.Latitude, *in.Longitude); err != nil {
		return MyProfile{}, err
	}
	var city *string
	if in.City != nil {
		cleaned := cleanText(*in.City, false)
		if utf8.RuneCountInString(cleaned) > MaxCityRunes {
			return MyProfile{}, ErrCityTooLong
		}
		if cleaned != "" {
			city = &cleaned
		}
	}
	err := s.repo.SetLocation(ctx, userID, CoarsenCoordinate(*in.Latitude), CoarsenCoordinate(*in.Longitude), city)
	if err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) (MyProfile, error) {
	if err := s.repo.ClearLocation(ctx, userID); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// GetCard returns another member's public profile if the viewer may see it.
func (s *Service) GetCard(ctx context.Context, viewerID, targetID string) (Card, error) {
	if viewerID == targetID {
		return Card{}, ErrProfileHidden
	}
	allowed, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return Card{}, err
	}
	if !allowed {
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

// Cards builds public cards for userIDs, preserving the input order. Callers
// are responsible for authorization (discovery or match membership).
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error) {
	if len(userIDs) == 0 {
		return []Card{}, nil
	}
	stored, err := s.repo.Cards(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.InterestsByUser(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.PhotosByUser(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	now := s.now()
	byID := make(map[string]Card, len(stored))
	for _, c := range stored {
		card := Card{
			UserID:    c.UserID,
			FirstName: c.FirstName,
			Age:       AgeAt(c.Birthdate, now),
			Gender:    c.Gender,
			Bio:       c.Bio,
			JobTitle:  c.JobTitle,
			City:      c.City,
			Interests: nonNilInterests(interests[c.UserID]),
			Photos:    s.signPhotos(photos[c.UserID], now),
			IsDemo:    c.IsDemo,
		}
		if c.DistanceKm != nil {
			rounded := RoundDistance(*c.DistanceKm)
			card.DistanceKm = &rounded
		}
		byID[c.UserID] = card
	}
	out := make([]Card, 0, len(userIDs))
	for _, id := range userIDs {
		if card, ok := byID[strings.ToLower(id)]; ok {
			out = append(out, card)
		}
	}
	return out, nil
}

func (s *Service) signPhotos(photos []storedPhoto, now time.Time) []Photo {
	out := make([]Photo, 0, len(photos))
	for _, p := range photos {
		out = append(out, Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID, now), Position: p.Position})
	}
	return out
}

func nonNilInterests(items []Interest) []Interest {
	if items == nil {
		return []Interest{}
	}
	return items
}
