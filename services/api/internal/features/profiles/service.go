package profiles

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/api/internal/platform/apperr"
	"example.com/api/internal/platform/media"
)

var (
	ErrProfileNotFound = apperr.NotFound("profile_not_found", "profile not found")
	ErrUnknownInterest = apperr.Invalid("invalid_interests", "unknown interest")
)

type Service struct {
	repo   Repository
	signer *media.Signer
	now    func() time.Time
}

func NewService(repo Repository, signer *media.Signer) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

// PhotoFromRow turns a stored photo into signed URLs.
func PhotoFromRow(signer *media.Signer, p PhotoRow) Photo {
	return Photo{
		ID:       p.ID,
		URL:      signer.PhotoURL(p.StorageKey + ".jpg"),
		ThumbURL: signer.PhotoURL(p.StorageKey + "_thumb.jpg"),
		Width:    p.Width,
		Height:   p.Height,
		Position: p.Position,
	}
}

func (s *Service) photos(rows []PhotoRow) []Photo {
	out := make([]Photo, 0, len(rows))
	for _, r := range rows {
		out = append(out, PhotoFromRow(s.signer, r))
	}
	return out
}

func (s *Service) GetMine(ctx context.Context, userID string) (MyProfile, error) {
	row, err := s.repo.GetMine(ctx, userID)
	if err != nil {
		if errors.Is(err, errRepoNotFound) {
			return MyProfile{}, ErrProfileNotFound
		}
		return MyProfile{}, err
	}
	p := row.MyProfile
	p.Birthdate = row.birth.Format(birthdateLayout)
	p.Age = Age(row.birth, s.now())

	ids := []string{userID}
	interests, err := s.repo.InterestsFor(ctx, ids)
	if err != nil {
		return MyProfile{}, err
	}
	photos, err := s.repo.PhotosFor(ctx, ids)
	if err != nil {
		return MyProfile{}, err
	}
	p.Interests = nonNil(interests[userID])
	p.Photos = s.photos(photos[userID])
	return p, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertProfileRequest) (MyProfile, error) {
	v, err := ValidateUpsert(req, s.now())
	if err != nil {
		return MyProfile{}, err
	}
	if len(v.InterestIDs) > 0 {
		n, err := s.repo.CountInterests(ctx, v.InterestIDs)
		if err != nil {
			return MyProfile{}, err
		}
		if n != len(v.InterestIDs) {
			return MyProfile{}, ErrUnknownInterest
		}
	}
	if err := s.repo.Upsert(ctx, userID, v); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) SetLocation(ctx context.Context, userID string, lat, lng float64, city *string) error {
	if err := ValidateLocation(lat, lng); err != nil {
		return err
	}
	if city != nil {
		c, ok := cleanText(*city, false)
		if !ok || utf8.RuneCountInString(c) > maxCity {
			return invalid("invalid_city", "city must be at most 80 characters")
		}
		c = strings.TrimSpace(c)
		city = &c
	}
	err := s.repo.SetLocation(ctx, userID, RoundCoordinate(lat), RoundCoordinate(lng), city)
	if errors.Is(err, errRepoNotFound) {
		return ErrProfileNotFound
	}
	return err
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	return s.repo.ClearLocation(ctx, userID)
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// PublicProfiles hydrates profiles for the given ids, preserving order and
// silently skipping ids without a profile. Callers are responsible for
// authorisation (blocks, visibility). Runs a constant number of queries.
func (s *Service) PublicProfiles(ctx context.Context, viewerID string, ids []string) ([]PublicProfile, error) {
	if len(ids) == 0 {
		return []PublicProfile{}, nil
	}
	rows, err := s.repo.PublicRows(ctx, viewerID, ids)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.InterestsFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.PhotosFor(ctx, ids)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]PublicProfile, 0, len(ids))
	for _, id := range ids {
		row, ok := rows[id]
		if !ok {
			continue
		}
		p := PublicProfile{
			UserID:    row.UserID,
			FirstName: row.FirstName,
			Age:       Age(row.Birthdate, now),
			Gender:    row.Gender,
			Bio:       row.Bio,
			JobTitle:  row.JobTitle,
			City:      row.City,
			IsDemo:    row.IsDemo,
			Interests: nonNil(interests[id]),
			Photos:    s.photos(photos[id]),
		}
		if row.ShowDist && row.Distance != nil {
			d := ApproxDistance(*row.Distance)
			p.DistanceKm = &d
		}
		out = append(out, p)
	}
	return out, nil
}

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
	list, err := s.PublicProfiles(ctx, viewerID, []string{targetID})
	if err != nil {
		return PublicProfile{}, err
	}
	if len(list) == 0 {
		return PublicProfile{}, ErrProfileNotFound
	}
	return list[0], nil
}

func nonNil[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}
