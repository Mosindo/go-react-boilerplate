package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/features/photos"
	"example.com/api/internal/platform/geo"
)

type Service struct {
	repo   Repository
	photos *photos.Service
	now    func() time.Time
}

func NewService(repo Repository, photoService *photos.Service) *Service {
	return &Service{repo: repo, photos: photoService, now: time.Now}
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// GetStored exposes the raw profile (used by discovery).
func (s *Service) GetStored(ctx context.Context, userID string) (StoredProfile, error) {
	return s.repo.Get(ctx, userID)
}

func (s *Service) GetMine(ctx context.Context, userID string) (MyProfile, error) {
	stored, err := s.repo.Get(ctx, userID)
	if err != nil {
		return MyProfile{}, err
	}
	interests, err := s.repo.InterestsByUsers(ctx, []string{userID})
	if err != nil {
		return MyProfile{}, err
	}
	photoList, err := s.photos.List(ctx, userID)
	if err != nil {
		return MyProfile{}, err
	}
	return MyProfile{
		UserID:      stored.UserID,
		FirstName:   stored.FirstName,
		Birthdate:   stored.Birthdate.Format("2006-01-02"),
		Age:         AgeOn(stored.Birthdate, s.now()),
		Gender:      stored.Gender,
		Bio:         stored.Bio,
		City:        stored.City,
		HasLocation: stored.Latitude != nil && stored.Longitude != nil,
		Interests:   nonNil(interests[userID]),
		Photos:      photoList,
		Preferences: stored.Preferences,
		Privacy:     Privacy{IsVisible: stored.IsVisible, ShowDistance: stored.ShowDistance},
		Completed:   len(photoList) > 0,
	}, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertProfileRequest) (MyProfile, error) {
	firstName, err := NormalizeFirstName(req.FirstName)
	if err != nil {
		return MyProfile{}, err
	}
	birthdate, err := ParseBirthdate(req.Birthdate, s.now())
	if err != nil {
		return MyProfile{}, err
	}
	if !ValidGender(req.Gender) {
		return MyProfile{}, ErrInvalidGender
	}
	bio, err := NormalizeText(req.Bio, MaxBioLen, ErrBioTooLong)
	if err != nil {
		return MyProfile{}, err
	}
	city, err := NormalizeText(req.City, MaxCityLen, ErrCityTooLong)
	if err != nil {
		return MyProfile{}, err
	}
	interestIDs, err := NormalizeInterestIDs(req.InterestIDs)
	if err != nil {
		return MyProfile{}, err
	}
	fields := ProfileFields{FirstName: firstName, Birthdate: birthdate, Gender: req.Gender, Bio: bio, City: city}
	defaults := DefaultPreferences(AgeOn(birthdate, s.now()))
	if err := s.repo.Upsert(ctx, userID, fields, interestIDs, defaults); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req PreferencesRequest) (MyProfile, error) {
	prefs, err := NormalizePreferences(Preferences(req))
	if err != nil {
		return MyProfile{}, err
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, req PrivacyRequest) (MyProfile, error) {
	if err := s.repo.UpdatePrivacy(ctx, userID, Privacy{IsVisible: *req.IsVisible, ShowDistance: *req.ShowDistance}); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) SetLocation(ctx context.Context, userID string, lat, lng float64) (MyProfile, error) {
	if !geo.ValidCoordinates(lat, lng) {
		return MyProfile{}, ErrInvalidLocation
	}
	roundedLat, roundedLng := geo.RoundCoordinate(lat), geo.RoundCoordinate(lng)
	if err := s.repo.SetLocation(ctx, userID, &roundedLat, &roundedLng); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) (MyProfile, error) {
	if err := s.repo.SetLocation(ctx, userID, nil, nil); err != nil {
		return MyProfile{}, err
	}
	return s.GetMine(ctx, userID)
}

// GetPublic returns another user's profile if the viewer may see it.
func (s *Service) GetPublic(ctx context.Context, viewerID, targetID string) (PublicProfile, error) {
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	if !ok {
		return PublicProfile{}, ErrProfileNotFound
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

// PublicProfiles assembles public profiles for targetIDs (order preserved)
// with a constant number of queries. Callers are responsible for authorization.
func (s *Service) PublicProfiles(ctx context.Context, viewerID string, targetIDs []string) ([]PublicProfile, error) {
	if len(targetIDs) == 0 {
		return []PublicProfile{}, nil
	}
	ids := append([]string{viewerID}, targetIDs...)
	stored, err := s.repo.GetMany(ctx, ids)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.InterestsByUsers(ctx, ids)
	if err != nil {
		return nil, err
	}
	photoMap, err := s.photos.PhotosByUsers(ctx, targetIDs)
	if err != nil {
		return nil, err
	}

	viewer, hasViewer := stored[viewerID]
	viewerInterests := map[int]bool{}
	for _, in := range interests[viewerID] {
		viewerInterests[in.ID] = true
	}

	now := s.now()
	out := make([]PublicProfile, 0, len(targetIDs))
	for _, id := range targetIDs {
		target, ok := stored[id]
		if !ok {
			continue
		}
		shared := []int{}
		for _, in := range interests[id] {
			if viewerInterests[in.ID] {
				shared = append(shared, in.ID)
			}
		}
		var distance *int
		if hasViewer && target.ShowDistance && viewer.Latitude != nil && viewer.Longitude != nil && target.Latitude != nil && target.Longitude != nil {
			d := geo.DisplayDistanceKm(geo.DistanceKm(*viewer.Latitude, *viewer.Longitude, *target.Latitude, *target.Longitude))
			distance = &d
		}
		out = append(out, PublicProfile{
			UserID:            target.UserID,
			FirstName:         target.FirstName,
			Age:               AgeOn(target.Birthdate, now),
			Gender:            target.Gender,
			Bio:               target.Bio,
			City:              target.City,
			DistanceKm:        distance,
			Interests:         nonNil(interests[id]),
			SharedInterestIDs: shared,
			Photos:            nonNilPhotos(photoMap[id]),
			IsDemo:            target.IsDemo,
		})
	}
	return out, nil
}

// IsValidationError reports whether err is a user input error.
func IsValidationError(err error) bool {
	for _, target := range []error{ErrInvalidFirstName, ErrInvalidBirthdate, ErrUnderage, ErrInvalidAge, ErrInvalidGender,
		ErrBioTooLong, ErrCityTooLong, ErrTooManyInterests, ErrUnknownInterest, ErrInvalidPreferences, ErrInvalidLocation} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func nonNil(list []Interest) []Interest {
	if list == nil {
		return []Interest{}
	}
	return list
}

func nonNilPhotos(list []photos.Photo) []photos.Photo {
	if list == nil {
		return []photos.Photo{}
	}
	return list
}
