package profiles

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/api/internal/platform/geo"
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

func (s *Service) GetOwn(ctx context.Context, userID string) (OwnProfile, error) {
	stored, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return OwnProfile{}, err
	}
	interests, err := s.repo.InterestsByUsers(ctx, []string{userID})
	if err != nil {
		return OwnProfile{}, err
	}
	photos, err := s.repo.PhotosByUsers(ctx, []string{userID})
	if err != nil {
		return OwnProfile{}, err
	}
	signed := s.SignPhotos(photos[userID])
	return OwnProfile{
		UserID:           stored.UserID,
		FirstName:        stored.FirstName,
		Birthdate:        stored.Birthdate.Format("2006-01-02"),
		Age:              Age(stored.Birthdate, s.now()),
		Gender:           stored.Gender,
		Bio:              stored.Bio,
		Occupation:       stored.Occupation,
		RelationshipGoal: stored.RelationshipGoal,
		City:             stored.City,
		HasLocation:      stored.Latitude != nil,
		Interests:        nonNilInterests(interests[userID]),
		Photos:           signed,
		Preferences:      stored.Preferences,
		Privacy:          stored.Privacy,
		Complete:         len(signed) > 0,
	}, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertProfileRequest) (OwnProfile, error) {
	name, err := ValidateFirstName(req.FirstName)
	if err != nil {
		return OwnProfile{}, err
	}
	birthdate, err := ParseBirthdate(req.Birthdate, s.now())
	if err != nil {
		return OwnProfile{}, err
	}
	gender := strings.ToLower(strings.TrimSpace(req.Gender))
	if !oneOf(gender, Genders) {
		return OwnProfile{}, ErrInvalidGender
	}
	goal := strings.TrimSpace(req.RelationshipGoal)
	if goal == "" {
		goal = "unsure"
	}
	if !oneOf(goal, RelationshipGoals) {
		return OwnProfile{}, ErrInvalidGoal
	}
	bio := CleanText(req.Bio)
	if utf8.RuneCountInString(bio) > MaxBioRunes {
		return OwnProfile{}, ErrBioTooLong
	}
	occupation := strings.Join(strings.Fields(CleanText(req.Occupation)), " ")
	if utf8.RuneCountInString(occupation) > MaxOccupationLen {
		return OwnProfile{}, ErrOccupationTooLong
	}
	interestedIn, err := NormalizeGenders(req.InterestedIn)
	if err != nil {
		return OwnProfile{}, err
	}
	slugs, err := NormalizeSlugs(req.Interests)
	if err != nil {
		return OwnProfile{}, err
	}
	interestIDs, err := s.repo.InterestIDsBySlugs(ctx, slugs)
	if err != nil {
		return OwnProfile{}, err
	}
	if len(interestIDs) != len(slugs) {
		return OwnProfile{}, ErrInvalidInterests
	}

	// The birthdate is fixed once set, so the age rule cannot be bypassed later.
	if existing, err := s.repo.GetProfile(ctx, userID); err == nil {
		if !existing.Birthdate.Equal(birthdate) {
			return OwnProfile{}, ErrBirthdateLocked
		}
	} else if !errors.Is(err, ErrProfileNotFound) {
		return OwnProfile{}, err
	}

	if err := s.repo.UpsertProfile(ctx, userID, ProfileFields{
		FirstName:        name,
		Birthdate:        birthdate,
		Gender:           gender,
		Bio:              bio,
		Occupation:       occupation,
		RelationshipGoal: goal,
		InterestedIn:     interestedIn,
	}, interestIDs); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req PreferencesRequest) (OwnProfile, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return OwnProfile{}, err
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, req PrivacyRequest) (OwnProfile, error) {
	current, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return OwnProfile{}, err
	}
	privacy := current.Privacy
	if req.Discoverable != nil {
		privacy.Discoverable = *req.Discoverable
	}
	if req.ShowDistance != nil {
		privacy.ShowDistance = *req.ShowDistance
	}
	if err := s.repo.UpdatePrivacy(ctx, userID, privacy); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

// UpdateLocation stores a coarse location (≈1 km grid). Sending null
// coordinates clears the stored location.
func (s *Service) UpdateLocation(ctx context.Context, userID string, req LocationRequest) (OwnProfile, error) {
	city := strings.Join(strings.Fields(CleanText(req.City)), " ")
	if utf8.RuneCountInString(city) > MaxCityRunes {
		return OwnProfile{}, ErrCityTooLong
	}
	var lat, lon *float64
	if req.Latitude != nil || req.Longitude != nil {
		if req.Latitude == nil || req.Longitude == nil || !geo.Valid(*req.Latitude, *req.Longitude) {
			return OwnProfile{}, ErrInvalidLocation
		}
		rLat, rLon := geo.Round(*req.Latitude), geo.Round(*req.Longitude)
		lat, lon = &rLat, &rLon
	}
	if err := s.repo.UpdateLocation(ctx, userID, lat, lon, city); err != nil {
		return OwnProfile{}, err
	}
	return s.GetOwn(ctx, userID)
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// GetCard returns another user's public profile if the viewer may see it.
func (s *Service) GetCard(ctx context.Context, viewerID, targetID string) (Card, error) {
	row, err := s.repo.GetVisibleCard(ctx, viewerID, targetID)
	if err != nil {
		return Card{}, err
	}
	cards, err := s.Hydrate(ctx, viewerID, []CardRow{row})
	if err != nil {
		return Card{}, err
	}
	return cards[0], nil
}

// Hydrate turns rows into public cards with photos and interests using a
// constant number of queries (no N+1).
func (s *Service) Hydrate(ctx context.Context, viewerID string, rows []CardRow) ([]Card, error) {
	if len(rows) == 0 {
		return []Card{}, nil
	}
	ids := make([]string, 0, len(rows)+1)
	for _, row := range rows {
		ids = append(ids, row.UserID)
	}
	interests, err := s.repo.InterestsByUsers(ctx, append(ids, viewerID))
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.PhotosByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	mine := map[string]bool{}
	for _, i := range interests[viewerID] {
		mine[i.Slug] = true
	}

	now := s.now()
	cards := make([]Card, 0, len(rows))
	for _, row := range rows {
		card := Card{
			UserID:           row.UserID,
			FirstName:        row.FirstName,
			Age:              Age(row.Birthdate, now),
			Gender:           row.Gender,
			Bio:              row.Bio,
			Occupation:       row.Occupation,
			RelationshipGoal: row.RelationshipGoal,
			City:             row.City,
			Interests:        nonNilInterests(interests[row.UserID]),
			SharedInterests:  []string{},
			Photos:           s.SignPhotos(photos[row.UserID]),
		}
		if row.DistanceKm != nil && row.ShowDistance && row.UserID != viewerID {
			km := geo.ApproxKm(*row.DistanceKm)
			card.DistanceKm = &km
		}
		if row.UserID != viewerID {
			for _, i := range card.Interests {
				if mine[i.Slug] {
					card.SharedInterests = append(card.SharedInterests, i.Slug)
				}
			}
		}
		cards = append(cards, card)
	}
	return cards, nil
}

// SignPhotos attaches short-lived signed URLs.
func (s *Service) SignPhotos(stored []StoredPhoto) []Photo {
	out := make([]Photo, 0, len(stored))
	for _, p := range stored {
		out = append(out, Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out
}

func nonNilInterests(in []Interest) []Interest {
	if in == nil {
		return []Interest{}
	}
	return in
}

// FirstName returns a user's first name for notification copy.
func (s *Service) FirstName(ctx context.Context, userID string) string {
	p, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return "votre match"
	}
	return p.FirstName
}
