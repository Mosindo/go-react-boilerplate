package profiles

import (
	"context"
	"errors"
	"time"

	"example.com/api/internal/platform/httpx"
	"example.com/api/internal/platform/media"
)

var (
	ErrProfileNotFound = httpx.NotFound("profile_not_found", "profile not found")
	ErrProfileRequired = httpx.Conflict("profile_required", "create your profile first")
	ErrUnknownInterest = httpx.BadRequest("invalid_interests", "unknown interest")
	ErrInvalidAgeRange = httpx.BadRequest("invalid_age_range", "age range must be between 18 and 99 with min <= max")
	ErrInvalidDistance = httpx.BadRequest("invalid_distance", "distance must be between 1 and 500 km")
	ErrInvalidHeight   = httpx.BadRequest("invalid_height", "height must be between 120 and 230 cm")
	ErrInvalidGender   = httpx.BadRequest("invalid_gender", "unknown gender")
)

type Service struct {
	repo   Repository
	signer *media.Signer
	now    func() time.Time
}

func NewService(repo Repository, signer *media.Signer) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func (s *Service) GetMine(ctx context.Context, userID string) (MyProfileResponse, error) {
	profile, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}
	prefs, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}
	interests, err := s.repo.GetUserInterests(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}
	photos, err := s.repo.GetPhotos(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}

	resp := MyProfileResponse{
		Photos:      s.PhotoResponses(photos),
		Interests:   interests,
		Preferences: toPreferencesResponse(prefs),
	}
	if profile != nil {
		resp.Profile = &OwnProfileResponse{
			FirstName:   profile.FirstName,
			Birthdate:   profile.Birthdate.Format("2006-01-02"),
			Age:         AgeOn(profile.Birthdate, s.now()),
			Gender:      profile.Gender,
			Bio:         profile.Bio,
			JobTitle:    profile.JobTitle,
			HeightCm:    profile.HeightCm,
			City:        profile.City,
			HasLocation: profile.HasLocation,
		}
	}
	resp.Onboarding = OnboardingResponse{
		Profile:  profile != nil,
		Photos:   len(photos) > 0,
		Location: profile != nil && profile.HasLocation,
	}
	resp.Onboarding.Complete = resp.Onboarding.Profile && resp.Onboarding.Photos && resp.Onboarding.Location
	return resp, nil
}

func (s *Service) UpsertProfile(ctx context.Context, userID string, req UpsertProfileRequest) (MyProfileResponse, error) {
	firstName, err := ValidateFirstName(req.FirstName)
	if err != nil {
		return MyProfileResponse{}, err
	}
	birthdate, err := ParseBirthdate(req.Birthdate, s.now())
	if err != nil {
		return MyProfileResponse{}, err
	}
	if !ValidGender(req.Gender) {
		return MyProfileResponse{}, ErrInvalidGender
	}
	bio, err := CleanText(req.Bio, MaxBioRunes, "bio", true)
	if err != nil {
		return MyProfileResponse{}, err
	}
	jobTitle, err := CleanText(req.JobTitle, MaxJobTitleRunes, "jobTitle", false)
	if err != nil {
		return MyProfileResponse{}, err
	}
	city, err := CleanText(req.City, MaxCityRunes, "city", false)
	if err != nil {
		return MyProfileResponse{}, err
	}
	if req.HeightCm != nil && (*req.HeightCm < MinHeightCm || *req.HeightCm > MaxHeightCm) {
		return MyProfileResponse{}, ErrInvalidHeight
	}
	interestIDs, err := NormalizeInterestIDs(req.InterestIDs)
	if err != nil {
		return MyProfileResponse{}, err
	}

	err = s.repo.UpsertProfile(ctx, Profile{
		UserID:    userID,
		FirstName: firstName,
		Birthdate: birthdate,
		Gender:    req.Gender,
		Bio:       bio,
		JobTitle:  jobTitle,
		HeightCm:  req.HeightCm,
		City:      city,
	}, interestIDs)
	if err != nil {
		if errors.Is(err, errRepoUnknownInterest) {
			return MyProfileResponse{}, ErrUnknownInterest
		}
		return MyProfileResponse{}, err
	}
	return s.GetMine(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (PreferencesResponse, error) {
	genders, err := NormalizeGenders(req.InterestedIn)
	if err != nil {
		return PreferencesResponse{}, err
	}
	if req.MinAge < MinAge || req.MaxAge > MaxAge || req.MinAge > req.MaxAge {
		return PreferencesResponse{}, ErrInvalidAgeRange
	}
	if req.MaxDistanceKm < MinDistanceKm || req.MaxDistanceKm > MaxDistanceKm {
		return PreferencesResponse{}, ErrInvalidDistance
	}
	prefs := Preferences{
		InterestedIn:  genders,
		MinAge:        req.MinAge,
		MaxAge:        req.MaxAge,
		MaxDistanceKm: req.MaxDistanceKm,
		Discoverable:  *req.Discoverable,
		ShowDistance:  *req.ShowDistance,
		ReadReceipts:  *req.ReadReceipts,
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return PreferencesResponse{}, err
	}
	return toPreferencesResponse(prefs), nil
}

// UpdateLocation stores a coarse position (rounded to ~1 km). Exact coordinates are never kept.
func (s *Service) UpdateLocation(ctx context.Context, userID string, req UpdateLocationRequest) error {
	lat, lng := *req.Latitude, *req.Longitude
	if err := ValidateCoordinates(lat, lng); err != nil {
		return err
	}
	var city *string
	if req.City != nil {
		cleaned, err := CleanText(*req.City, MaxCityRunes, "city", false)
		if err != nil {
			return err
		}
		if cleaned != "" {
			city = &cleaned
		}
	}
	err := s.repo.UpdateLocation(ctx, userID, RoundCoordinate(lat), RoundCoordinate(lng), city)
	if errors.Is(err, errRepoNotFound) {
		return ErrProfileRequired
	}
	return err
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// GetPublic returns another member's profile if the viewer is allowed to see it.
func (s *Service) GetPublic(ctx context.Context, viewerID, targetID string) (PublicProfileResponse, error) {
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return PublicProfileResponse{}, err
	}
	if !ok {
		return PublicProfileResponse{}, ErrProfileNotFound
	}
	cards, err := s.PublicCards(ctx, viewerID, []string{targetID})
	if err != nil {
		return PublicProfileResponse{}, err
	}
	card, ok := cards[targetID]
	if !ok {
		return PublicProfileResponse{}, ErrProfileNotFound
	}
	return card, nil
}

// PublicCards renders public profiles for the given users, relative to the viewer.
// Callers are responsible for authorization (discovery eligibility, match membership).
func (s *Service) PublicCards(ctx context.Context, viewerID string, userIDs []string) (map[string]PublicProfileResponse, error) {
	profiles, err := s.repo.LoadPublicProfiles(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	viewerInterests, err := s.repo.GetUserInterests(ctx, viewerID)
	if err != nil {
		return nil, err
	}
	mine := make(map[int]bool, len(viewerInterests))
	for _, in := range viewerInterests {
		mine[in.ID] = true
	}

	now := s.now()
	out := make(map[string]PublicProfileResponse, len(profiles))
	for id, p := range profiles {
		interests := make([]PublicInterestResponse, 0, len(p.Interests))
		for _, in := range p.Interests {
			interests = append(interests, PublicInterestResponse{ID: in.ID, Label: in.Label, Shared: mine[in.ID] && id != viewerID})
		}
		var distance *int
		if p.DistanceKm != nil && id != viewerID {
			d := ApproximateDistanceKm(*p.DistanceKm)
			distance = &d
		}
		out[id] = PublicProfileResponse{
			UserID:     p.UserID,
			FirstName:  p.FirstName,
			Age:        AgeOn(p.Birthdate, now),
			Gender:     p.Gender,
			Bio:        p.Bio,
			JobTitle:   p.JobTitle,
			HeightCm:   p.HeightCm,
			City:       p.City,
			DistanceKm: distance,
			IsDemo:     p.IsDemo,
			Photos:     s.PhotoResponses(p.Photos),
			Interests:  interests,
		}
	}
	return out, nil
}

// PhotoResponses converts stored photos into signed, short-lived URLs.
func (s *Service) PhotoResponses(photos []Photo) []PhotoResponse {
	out := make([]PhotoResponse, 0, len(photos))
	for _, p := range photos {
		out = append(out, PhotoResponse{
			ID:       p.ID,
			URL:      s.signer.URL(p.StorageKey),
			Position: p.Position,
			Width:    p.Width,
			Height:   p.Height,
		})
	}
	return out
}

func toPreferencesResponse(p Preferences) PreferencesResponse {
	return PreferencesResponse{
		InterestedIn:  p.InterestedIn,
		MinAge:        p.MinAge,
		MaxAge:        p.MaxAge,
		MaxDistanceKm: p.MaxDistanceKm,
		Discoverable:  p.Discoverable,
		ShowDistance:  p.ShowDistance,
		ReadReceipts:  p.ReadReceipts,
	}
}
