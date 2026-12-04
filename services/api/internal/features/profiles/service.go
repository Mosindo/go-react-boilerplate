package profiles

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"example.com/api/internal/platform/geo"
	"example.com/api/internal/platform/storage"
)

const (
	MinAge          = 18
	MaxAge          = 100
	maxFirstName    = 40
	maxBio          = 500
	maxJobTitle     = 60
	maxCity         = 80
	MaxInterests    = 10
	MaxDistanceKm   = 500
	MinPreferredAge = 18
	MaxPreferredAge = 99
)

// ValidationError carries a stable code and a user-facing message.
type ValidationError struct {
	Code    string
	Message string
}

func (e *ValidationError) Error() string { return e.Code }

func invalid(code, message string) error { return &ValidationError{Code: code, Message: message} }

var (
	ErrProfileRequired = errors.New("profile required")
	ErrNotFound        = errors.New("profile not found")
)

type Service struct {
	repo   Repository
	signer *storage.Signer
	now    func() time.Time
}

func NewService(repo Repository, signer *storage.Signer) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

// AgeAt returns the age in full years at the given date.
func AgeAt(birthdate, at time.Time) int {
	years := at.Year() - birthdate.Year()
	if at.Month() < birthdate.Month() || (at.Month() == birthdate.Month() && at.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// ValidateProfile normalises and validates profile input. Age gating (18+)
// is enforced here, server-side.
func ValidateProfile(req UpsertProfileRequest, now time.Time) (ProfileInput, error) {
	firstName := strings.Join(strings.Fields(req.FirstName), " ")
	if firstName == "" || utf8.RuneCountInString(firstName) > maxFirstName {
		return ProfileInput{}, invalid("invalid_first_name", "Le prénom doit contenir entre 1 et 40 caractères.")
	}
	for _, r := range firstName {
		if !unicode.IsLetter(r) && r != ' ' && r != '-' && r != '\'' && r != '’' {
			return ProfileInput{}, invalid("invalid_first_name", "Le prénom ne peut contenir que des lettres, espaces, tirets et apostrophes.")
		}
	}

	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(req.Birthdate))
	if err != nil {
		return ProfileInput{}, invalid("invalid_birthdate", "Date de naissance invalide (format AAAA-MM-JJ).")
	}
	age := AgeAt(birthdate, now)
	if age < MinAge {
		return ProfileInput{}, invalid("underage", "Lueur est réservé aux personnes majeures (18 ans et plus).")
	}
	if age > MaxAge {
		return ProfileInput{}, invalid("invalid_birthdate", "Date de naissance invalide.")
	}

	gender := strings.TrimSpace(req.Gender)
	if !slices.Contains(Genders, gender) {
		return ProfileInput{}, invalid("invalid_gender", "Genre invalide.")
	}

	bio := strings.TrimSpace(req.Bio)
	if utf8.RuneCountInString(bio) > maxBio {
		return ProfileInput{}, invalid("invalid_bio", "La bio est limitée à 500 caractères.")
	}
	jobTitle := strings.Join(strings.Fields(req.JobTitle), " ")
	if utf8.RuneCountInString(jobTitle) > maxJobTitle {
		return ProfileInput{}, invalid("invalid_job_title", "Le métier est limité à 60 caractères.")
	}
	city := strings.Join(strings.Fields(req.City), " ")
	if utf8.RuneCountInString(city) > maxCity {
		return ProfileInput{}, invalid("invalid_city", "La ville est limitée à 80 caractères.")
	}

	interestIDs := make([]int, 0, len(req.InterestIDs))
	for _, id := range req.InterestIDs {
		if id <= 0 || id > 32767 {
			return ProfileInput{}, invalid("invalid_interests", "Centre d'intérêt inconnu.")
		}
		if !slices.Contains(interestIDs, id) {
			interestIDs = append(interestIDs, id)
		}
	}
	if len(interestIDs) > MaxInterests {
		return ProfileInput{}, invalid("invalid_interests", "10 centres d'intérêt maximum.")
	}

	return ProfileInput{
		FirstName:   firstName,
		Birthdate:   birthdate,
		Gender:      gender,
		Bio:         bio,
		JobTitle:    jobTitle,
		City:        city,
		InterestIDs: interestIDs,
	}, nil
}

// ValidatePreferences checks discovery preferences.
func ValidatePreferences(req PreferencesRequest) (Preferences, error) {
	interestedIn := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		g = strings.TrimSpace(g)
		if !slices.Contains(Genders, g) {
			return Preferences{}, invalid("invalid_interested_in", "Genre recherché invalide.")
		}
		if !slices.Contains(interestedIn, g) {
			interestedIn = append(interestedIn, g)
		}
	}
	if len(interestedIn) == 0 {
		return Preferences{}, invalid("invalid_interested_in", "Choisissez au moins un genre.")
	}
	if req.AgeMin < MinPreferredAge || req.AgeMax > MaxPreferredAge || req.AgeMin > req.AgeMax {
		return Preferences{}, invalid("invalid_age_range", "Tranche d'âge invalide (18 à 99 ans).")
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, invalid("invalid_distance", "Distance invalide (1 à 500 km).")
	}
	return Preferences{InterestedIn: interestedIn, AgeMin: req.AgeMin, AgeMax: req.AgeMax, MaxDistanceKm: req.MaxDistanceKm}, nil
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) MyProfile(ctx context.Context, userID string) (MyProfileResponse, error) {
	own, err := s.repo.GetOwnProfile(ctx, userID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return MyProfileResponse{}, err
	}
	prefs, err := s.repo.GetPreferences(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		prefs = DefaultPreferences()
	} else if err != nil {
		return MyProfileResponse{}, err
	}

	resp := MyProfileResponse{Preferences: prefs}
	if own != nil {
		own.Age = AgeAt(mustParseDate(own.Birthdate), s.now())
		s.signPhotos(own.Photos)
		resp.Profile = own
		resp.Complete = own.HasLocation && len(own.Photos) > 0
	}
	return resp, nil
}

func (s *Service) UpsertProfile(ctx context.Context, userID string, req UpsertProfileRequest) (MyProfileResponse, error) {
	input, err := ValidateProfile(req, s.now())
	if err != nil {
		return MyProfileResponse{}, err
	}
	if len(input.InterestIDs) > 0 {
		known, err := s.repo.CountInterests(ctx, input.InterestIDs)
		if err != nil {
			return MyProfileResponse{}, err
		}
		if known != len(input.InterestIDs) {
			return MyProfileResponse{}, invalid("invalid_interests", "Centre d'intérêt inconnu.")
		}
	}
	if err := s.repo.UpsertProfile(ctx, userID, input); err != nil {
		return MyProfileResponse{}, err
	}
	return s.MyProfile(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req PreferencesRequest) (MyProfileResponse, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return MyProfileResponse{}, err
	}
	if err := s.repo.UpsertPreferences(ctx, userID, prefs); err != nil {
		return MyProfileResponse{}, err
	}
	return s.MyProfile(ctx, userID)
}

// UpdateLocation stores a coarsened position (~1 km grid), never the raw GPS fix.
func (s *Service) UpdateLocation(ctx context.Context, userID string, req LocationRequest) (MyProfileResponse, error) {
	if req.Latitude == nil || req.Longitude == nil || !geo.ValidCoordinates(*req.Latitude, *req.Longitude) {
		return MyProfileResponse{}, invalid("invalid_location", "Position invalide.")
	}
	city := strings.Join(strings.Fields(req.City), " ")
	if utf8.RuneCountInString(city) > maxCity {
		return MyProfileResponse{}, invalid("invalid_city", "La ville est limitée à 80 caractères.")
	}
	lat, lon := geo.Coarsen(*req.Latitude, *req.Longitude)
	if err := s.repo.UpdateLocation(ctx, userID, lat, lon, city); err != nil {
		if errors.Is(err, ErrNotFound) {
			return MyProfileResponse{}, ErrProfileRequired
		}
		return MyProfileResponse{}, err
	}
	return s.MyProfile(ctx, userID)
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, req PrivacyRequest) (MyProfileResponse, error) {
	if err := s.repo.UpdatePrivacy(ctx, userID, *req.Discoverable, *req.ShowDistance); err != nil {
		if errors.Is(err, ErrNotFound) {
			return MyProfileResponse{}, ErrProfileRequired
		}
		return MyProfileResponse{}, err
	}
	return s.MyProfile(ctx, userID)
}

// PublicProfile returns another user's profile when the viewer may see it:
// no block in either direction and either discoverable or matched.
func (s *Service) PublicProfile(ctx context.Context, viewerID, targetID string) (PublicProfile, error) {
	if viewerID == targetID {
		return PublicProfile{}, ErrNotFound
	}
	allowed, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return PublicProfile{}, err
	}
	if !allowed {
		return PublicProfile{}, ErrNotFound
	}
	cards, err := s.Cards(ctx, viewerID, []string{targetID})
	if err != nil {
		return PublicProfile{}, err
	}
	if len(cards) == 0 {
		return PublicProfile{}, ErrNotFound
	}
	return cards[0], nil
}

// Cards hydrates public profiles in three queries whatever the number of ids
// (profiles+distance, photos, interests) and preserves the requested order.
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) ([]PublicProfile, error) {
	if len(userIDs) == 0 {
		return []PublicProfile{}, nil
	}
	cards, err := s.repo.LoadCards(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]PublicProfile, len(cards))
	for _, card := range cards {
		s.signPhotos(card.Photos)
		byID[card.ID] = card
	}
	ordered := make([]PublicProfile, 0, len(cards))
	for _, id := range userIDs {
		if card, ok := byID[id]; ok {
			ordered = append(ordered, card)
		}
	}
	return ordered, nil
}

func (s *Service) signPhotos(photos []Photo) {
	for i := range photos {
		photos[i].URL = s.signer.URL(photos[i].URL)
	}
}

func mustParseDate(raw string) time.Time {
	t, _ := time.Parse("2006-01-02", raw)
	return t
}
