package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/photos"
)

// PhotoViews is the subset of the photos service profiles depends on.
type PhotoViews interface {
	List(ctx context.Context, userID string) ([]photos.View, error)
	ViewsForUsers(ctx context.Context, userIDs []string) (map[string][]photos.View, error)
}

type Service struct {
	repo   Repository
	photos PhotoViews
	now    func() time.Time
}

func NewService(repo Repository, photoViews PhotoViews) *Service {
	return &Service{repo: repo, photos: photoViews, now: time.Now}
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// Mine returns the caller's full profile state, used by onboarding and the
// profile editor. It also refreshes the activity timestamp.
func (s *Service) Mine(ctx context.Context, userID string) (MyProfileResponse, error) {
	out := MyProfileResponse{Photos: []photos.View{}}

	profile, err := s.repo.GetProfile(ctx, userID)
	switch {
	case err == nil:
		interests, err := s.interestsByUser(ctx, []string{userID})
		if err != nil {
			return MyProfileResponse{}, err
		}
		view := s.toProfileView(profile, interests[userID])
		out.Profile = &view
		out.Completion.HasProfile = true
		out.Completion.HasLocation = profile.HasLocation
		_ = s.repo.Touch(ctx, userID)
	case errors.Is(err, ErrProfileNotFound):
	default:
		return MyProfileResponse{}, err
	}

	prefs, err := s.repo.GetPreferences(ctx, userID)
	switch {
	case err == nil:
		out.Preferences = &PreferencesView{
			InterestedIn:  prefs.InterestedIn,
			AgeMin:        prefs.AgeMin,
			AgeMax:        prefs.AgeMax,
			MaxDistanceKm: prefs.MaxDistanceKm,
		}
		out.Completion.HasPreferences = true
	case errors.Is(err, ErrProfileNotFound):
	default:
		return MyProfileResponse{}, err
	}

	views, err := s.photos.List(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}
	out.Photos = views
	out.Completion.HasPhoto = len(views) > 0
	out.Completion.IsComplete = out.Completion.HasProfile && out.Completion.HasPreferences && out.Completion.HasPhoto
	return out, nil
}

func (s *Service) UpsertProfile(ctx context.Context, userID string, req UpsertProfileRequest) (MyProfileResponse, error) {
	in, err := NormalizeProfile(req, s.now())
	if err != nil {
		return MyProfileResponse{}, err
	}
	if err := s.repo.UpsertProfile(ctx, userID, in); err != nil {
		if errors.Is(err, ErrUnknownInterest) {
			return MyProfileResponse{}, invalid("interestIds", "unknown interest")
		}
		if isCheckViolation(err) {
			return MyProfileResponse{}, invalid("profile", "profile data is invalid")
		}
		return MyProfileResponse{}, err
	}
	return s.Mine(ctx, userID)
}

func (s *Service) UpsertPreferences(ctx context.Context, userID string, req PreferencesRequest) (MyProfileResponse, error) {
	prefs, err := NormalizePreferences(req)
	if err != nil {
		return MyProfileResponse{}, err
	}
	if err := s.repo.UpsertPreferences(ctx, userID, prefs); err != nil {
		return MyProfileResponse{}, err
	}
	return s.Mine(ctx, userID)
}

// SetLocation stores a coarse location (about 1 km grid). The profile must
// exist first.
func (s *Service) SetLocation(ctx context.Context, userID string, lat, lon float64) (MyProfileResponse, error) {
	rlat, rlon := RoundCoordinate(lat), RoundCoordinate(lon)
	if err := s.repo.SetLocation(ctx, userID, &rlat, &rlon); err != nil {
		return MyProfileResponse{}, err
	}
	return s.Mine(ctx, userID)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) (MyProfileResponse, error) {
	if err := s.repo.SetLocation(ctx, userID, nil, nil); err != nil {
		return MyProfileResponse{}, err
	}
	return s.Mine(ctx, userID)
}

func (s *Service) SetPrivacy(ctx context.Context, userID string, req PrivacyRequest) (MyProfileResponse, error) {
	if err := s.repo.SetPrivacy(ctx, userID, req.Discoverable, req.ShowDistance); err != nil {
		return MyProfileResponse{}, err
	}
	return s.Mine(ctx, userID)
}

// Cards renders public cards for userIDs, preserving the input order and
// silently skipping users that no longer exist. Three queries per batch:
// profiles, photos and interests (no N+1).
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error) {
	if len(userIDs) == 0 {
		return []Card{}, nil
	}
	rows, err := s.repo.CardRows(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	interestIDs := append([]string{viewerID}, userIDs...)
	interests, err := s.interestsByUser(ctx, interestIDs)
	if err != nil {
		return nil, err
	}
	photoViews, err := s.photos.ViewsForUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	viewerInterests := make(map[int]struct{}, len(interests[viewerID]))
	for _, i := range interests[viewerID] {
		viewerInterests[i.ID] = struct{}{}
	}

	byID := make(map[string]CardRow, len(rows))
	for _, row := range rows {
		byID[row.UserID] = row
	}
	now := s.now()
	cards := make([]Card, 0, len(userIDs))
	for _, id := range userIDs {
		row, ok := byID[id]
		if !ok {
			continue
		}
		card := Card{
			UserID:           row.UserID,
			FirstName:        row.FirstName,
			Age:              AgeOn(row.Birthdate, now),
			Gender:           row.Gender,
			Bio:              row.Bio,
			JobTitle:         row.JobTitle,
			Education:        row.Education,
			City:             row.City,
			HeightCm:         row.HeightCm,
			RelationshipGoal: row.RelationshipGoal,
			Interests:        interests[id],
			Photos:           photoViews[id],
			IsDemo:           row.IsDemo,
		}
		if card.Interests == nil {
			card.Interests = []Interest{}
		}
		if card.Photos == nil {
			card.Photos = []photos.View{}
		}
		for _, i := range card.Interests {
			if _, shared := viewerInterests[i.ID]; shared {
				card.SharedInterests++
			}
		}
		if row.DistanceKm != nil {
			d := ApproxDistanceKm(*row.DistanceKm)
			card.DistanceKm = &d
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func (s *Service) interestsByUser(ctx context.Context, userIDs []string) (map[string][]Interest, error) {
	rows, err := s.repo.InterestsForUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]Interest, len(userIDs))
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.Interest)
	}
	return out, nil
}

func (s *Service) toProfileView(p Profile, interests []Interest) ProfileView {
	if interests == nil {
		interests = []Interest{}
	}
	return ProfileView{
		FirstName:         p.FirstName,
		Birthdate:         p.Birthdate.Format("2006-01-02"),
		Age:               AgeOn(p.Birthdate, s.now()),
		Gender:            p.Gender,
		Bio:               p.Bio,
		JobTitle:          p.JobTitle,
		Education:         p.Education,
		City:              p.City,
		HeightCm:          p.HeightCm,
		RelationshipGoal:  p.RelationshipGoal,
		Interests:         interests,
		HasLocation:       p.HasLocation,
		LocationUpdatedAt: p.LocationUpdatedAt,
		Discoverable:      p.Discoverable,
		ShowDistance:      p.ShowDistance,
	}
}
