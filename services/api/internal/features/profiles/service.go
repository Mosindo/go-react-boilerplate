package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/httpx"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Get(ctx context.Context, userID string, urlFor func(string) string) (OwnProfile, error) {
	p, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return OwnProfile{}, err
	}
	return s.toOwn(p, urlFor), nil
}

func (s *Service) Upsert(ctx context.Context, userID string, in ProfileInput, urlFor func(string) string) (OwnProfile, error) {
	valid, err := ValidateProfile(in, s.now())
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.UpsertProfile(ctx, userID, valid); err != nil {
		if errors.Is(err, ErrUnknownInterest) {
			return OwnProfile{}, httpx.NewValidationError("interestIds", "unknown interest")
		}
		return OwnProfile{}, err
	}
	return s.Get(ctx, userID, urlFor)
}

func (s *Service) SetLocation(ctx context.Context, userID string, in LocationInput) error {
	lat, lon, err := ValidateLocation(in)
	if err != nil {
		return err
	}
	return s.repo.SetLocation(ctx, userID, lat, lon)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	return s.repo.ClearLocation(ctx, userID)
}

func (s *Service) SetVisibility(ctx context.Context, userID string, in VisibilityInput, urlFor func(string) string) (OwnProfile, error) {
	if in.IsVisible == nil {
		return OwnProfile{}, httpx.NewValidationError("isVisible", "required")
	}
	if err := s.repo.SetVisibility(ctx, userID, *in.IsVisible); err != nil {
		return OwnProfile{}, err
	}
	return s.Get(ctx, userID, urlFor)
}

func (s *Service) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	p, _, err := s.repo.GetPreferences(ctx, userID)
	return p, err
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, in Preferences) (Preferences, error) {
	valid, err := ValidatePreferences(in)
	if err != nil {
		return Preferences{}, err
	}
	if err := s.repo.UpsertPreferences(ctx, userID, valid); err != nil {
		return Preferences{}, err
	}
	return valid, nil
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) toOwn(p StoredProfile, urlFor func(string) string) OwnProfile {
	photos := make([]Photo, 0, len(p.Photos))
	for _, ph := range p.Photos {
		photos = append(photos, ph.ToPhoto(urlFor))
	}
	interests := p.Interests
	if interests == nil {
		interests = []Interest{}
	}
	return OwnProfile{
		UserID:           p.UserID,
		FirstName:        p.FirstName,
		Birthdate:        p.Birthdate.Format("2006-01-02"),
		Age:              AgeAt(p.Birthdate, s.now()),
		Gender:           p.Gender,
		Bio:              p.Bio,
		City:             p.City,
		JobTitle:         p.JobTitle,
		HeightCm:         p.HeightCm,
		RelationshipGoal: p.RelationshipGoal,
		Interests:        interests,
		Photos:           photos,
		HasLocation:      p.HasLocation,
		IsVisible:        p.IsVisible,
		IsComplete:       len(photos) > 0,
		UpdatedAt:        p.UpdatedAt,
	}
}
