package profiles

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	apperr "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/geo"
)

const (
	MinAge           = 18
	MaxAge           = 99
	MaxInterests     = 10
	maxFirstNameLen  = 40
	maxBioLen        = 500
	maxJobTitleLen   = 80
	maxCityLen       = 80
	maxDistanceLimit = 500
)

var (
	ErrInvalidFirstName   = apperr.BadRequest("invalid_first_name", "prénom invalide (1 à 40 lettres)")
	ErrInvalidBirthdate   = apperr.BadRequest("invalid_birthdate", "date de naissance invalide (format AAAA-MM-JJ)")
	ErrUnderage           = apperr.BadRequest("underage", "l'application est réservée aux personnes majeures")
	ErrInvalidGender      = apperr.BadRequest("invalid_gender", "genre invalide")
	ErrTextTooLong        = apperr.BadRequest("text_too_long", "texte trop long")
	ErrInvalidInterests   = apperr.BadRequest("invalid_interests", "centres d'intérêt invalides (10 maximum)")
	ErrInvalidPreferences = apperr.BadRequest("invalid_preferences", "préférences invalides")
	ErrInvalidLocation    = apperr.BadRequest("invalid_location", "coordonnées invalides")
	ErrProfileRequired    = apperr.BadRequest("profile_required", "complétez d'abord votre profil")
	ErrProfileNotFound    = apperr.NotFound("profile_not_found", "profil introuvable")
)

// PhotoURLSigner turns a photo id into a short-lived URL.
type PhotoURLSigner interface {
	PhotoURL(photoID string) string
}

type Service struct {
	repo   Repository
	signer PhotoURLSigner
	now    func() time.Time

	interestsOnce sync.Once
	interestSet   map[string]struct{}
	interestsErr  error
}

func NewService(repo Repository, signer PhotoURLSigner) *Service {
	return &Service{repo: repo, signer: signer, now: time.Now}
}

func DefaultPreferences() Preferences {
	return Preferences{
		InterestedIn:   []string{},
		AgeMin:         MinAge,
		AgeMax:         MaxAge,
		MaxDistanceKm:  50,
		IsDiscoverable: true,
		ShowDistance:   true,
	}
}

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) Own(ctx context.Context, userID string) (OwnProfileResponse, error) {
	stored, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return OwnProfileResponse{}, err
	}
	prefs, hasPrefs, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return OwnProfileResponse{}, err
	}
	photos, err := s.repo.LoadPhotos(ctx, []string{userID})
	if err != nil {
		return OwnProfileResponse{}, err
	}
	interests, err := s.repo.LoadInterests(ctx, []string{userID})
	if err != nil {
		return OwnProfileResponse{}, err
	}

	resp := OwnProfileResponse{
		Preferences: prefs,
		Photos:      s.photoViews(photos[userID]),
		Interests:   nonNil(interests[userID]),
	}
	if stored != nil {
		resp.Profile = &Profile{
			FirstName:         stored.FirstName,
			Birthdate:         stored.Birthdate.Format(time.DateOnly),
			Age:               AgeOn(stored.Birthdate, s.now()),
			Gender:            stored.Gender,
			Bio:               stored.Bio,
			JobTitle:          stored.JobTitle,
			City:              stored.City,
			HasLocation:       stored.HasLocation,
			LocationUpdatedAt: stored.LocationUpdatedAt,
		}
	}
	resp.Completion = Completion{
		HasProfile:     stored != nil,
		HasPreferences: hasPrefs && len(prefs.InterestedIn) > 0,
		PhotoCount:     len(resp.Photos),
	}
	resp.Completion.IsComplete = resp.Completion.HasProfile && resp.Completion.HasPreferences && resp.Completion.PhotoCount > 0
	return resp, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (OwnProfileResponse, error) {
	in, err := ValidateProfile(req, s.now())
	if err != nil {
		return OwnProfileResponse{}, err
	}
	known, err := s.knownInterests(ctx)
	if err != nil {
		return OwnProfileResponse{}, err
	}
	for _, slug := range in.Interests {
		if _, ok := known[slug]; !ok {
			return OwnProfileResponse{}, ErrInvalidInterests
		}
	}
	if err := s.repo.UpsertProfile(ctx, userID, in); err != nil {
		return OwnProfileResponse{}, err
	}
	return s.Own(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (OwnProfileResponse, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return OwnProfileResponse{}, err
	}
	profile, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return OwnProfileResponse{}, err
	}
	if profile == nil {
		return OwnProfileResponse{}, ErrProfileRequired
	}
	if err := s.repo.UpdatePreferences(ctx, userID, prefs); err != nil {
		return OwnProfileResponse{}, err
	}
	return s.Own(ctx, userID)
}

// UpdateLocation stores the position snapped to a ~1 km grid.
func (s *Service) UpdateLocation(ctx context.Context, userID string, lat, lng float64) (OwnProfileResponse, error) {
	if !geo.ValidCoordinates(lat, lng) {
		return OwnProfileResponse{}, ErrInvalidLocation
	}
	if err := s.repo.UpdateLocation(ctx, userID, geo.Snap(lat), geo.Snap(lng)); err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return OwnProfileResponse{}, ErrProfileRequired
		}
		return OwnProfileResponse{}, err
	}
	return s.Own(ctx, userID)
}

func (s *Service) ClearLocation(ctx context.Context, userID string) (OwnProfileResponse, error) {
	if err := s.repo.ClearLocation(ctx, userID); err != nil {
		return OwnProfileResponse{}, err
	}
	return s.Own(ctx, userID)
}

// Public returns another member's profile when the viewer may see it.
func (s *Service) Public(ctx context.Context, viewerID, targetID string) (PublicProfile, error) {
	card, err := s.repo.GetVisibleCard(ctx, viewerID, targetID)
	if err != nil {
		if errors.Is(err, ErrRepositoryNotFound) {
			return PublicProfile{}, ErrProfileNotFound
		}
		return PublicProfile{}, err
	}
	out, err := s.BuildPublic(ctx, []Card{card})
	if err != nil {
		return PublicProfile{}, err
	}
	return out[0], nil
}

// BuildPublic turns cards into public profiles, loading photos and interests
// for all of them in two queries (no N+1).
func (s *Service) BuildPublic(ctx context.Context, cards []Card) ([]PublicProfile, error) {
	ids := make([]string, len(cards))
	for i, c := range cards {
		ids[i] = c.UserID
	}
	photos, err := s.repo.LoadPhotos(ctx, ids)
	if err != nil {
		return nil, err
	}
	interests, err := s.repo.LoadInterests(ctx, ids)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := make([]PublicProfile, len(cards))
	for i, c := range cards {
		p := PublicProfile{
			UserID:    c.UserID,
			FirstName: c.FirstName,
			Age:       AgeOn(c.Birthdate, now),
			Gender:    c.Gender,
			Bio:       c.Bio,
			JobTitle:  c.JobTitle,
			City:      c.City,
			IsDemo:    c.IsDemo,
			Photos:    s.photoViews(photos[c.UserID]),
			Interests: nonNil(interests[c.UserID]),
		}
		if c.DistanceKm != nil && c.ShowDistance {
			km := geo.ApproxKm(*c.DistanceKm)
			p.DistanceKm = &km
		}
		out[i] = p
	}
	return out, nil
}

// PrimaryPhotoURLs returns a signed URL for the first photo of each user.
func (s *Service) PrimaryPhotoURLs(ctx context.Context, userIDs []string) (map[string]string, error) {
	photos, err := s.repo.LoadPhotos(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(photos))
	for userID, list := range photos {
		if len(list) > 0 {
			out[userID] = s.signer.PhotoURL(list[0].ID)
		}
	}
	return out, nil
}

func (s *Service) photoViews(list []StoredPhoto) []Photo {
	out := make([]Photo, 0, len(list))
	for _, p := range list {
		out = append(out, Photo{ID: p.ID, URL: s.signer.PhotoURL(p.ID), Position: p.Position, Width: p.Width, Height: p.Height})
	}
	return out
}

func (s *Service) knownInterests(ctx context.Context) (map[string]struct{}, error) {
	s.interestsOnce.Do(func() {
		list, err := s.repo.ListInterests(ctx)
		if err != nil {
			s.interestsErr = err
			return
		}
		s.interestSet = make(map[string]struct{}, len(list))
		for _, i := range list {
			s.interestSet[i.Slug] = struct{}{}
		}
	})
	if s.interestsErr != nil {
		// Allow a retry on the next call.
		err := s.interestsErr
		s.interestsOnce = sync.Once{}
		s.interestsErr = nil
		return nil, err
	}
	return s.interestSet, nil
}

// AgeOn returns the age in full years at the given date.
func AgeOn(birthdate, at time.Time) int {
	at = at.UTC()
	years := at.Year() - birthdate.Year()
	if at.Month() < birthdate.Month() || (at.Month() == birthdate.Month() && at.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// ValidateProfile normalises and validates a profile update.
func ValidateProfile(req UpdateProfileRequest, now time.Time) (ProfileInput, error) {
	firstName := collapseSpaces(req.FirstName)
	if !validFirstName(firstName) {
		return ProfileInput{}, ErrInvalidFirstName
	}
	birthdate, err := time.Parse(time.DateOnly, strings.TrimSpace(req.Birthdate))
	if err != nil {
		return ProfileInput{}, ErrInvalidBirthdate
	}
	age := AgeOn(birthdate, now)
	if age < MinAge {
		return ProfileInput{}, ErrUnderage
	}
	if age > MaxAge+20 {
		return ProfileInput{}, ErrInvalidBirthdate
	}
	gender := strings.TrimSpace(req.Gender)
	if !slices.Contains(Genders, gender) {
		return ProfileInput{}, ErrInvalidGender
	}
	bio, ok := cleanText(req.Bio, maxBioLen, true)
	if !ok {
		return ProfileInput{}, ErrTextTooLong
	}
	job, ok := cleanText(req.JobTitle, maxJobTitleLen, false)
	if !ok {
		return ProfileInput{}, ErrTextTooLong
	}
	city, ok := cleanText(req.City, maxCityLen, false)
	if !ok {
		return ProfileInput{}, ErrTextTooLong
	}
	interests := make([]string, 0, len(req.Interests))
	for _, slug := range req.Interests {
		slug = strings.TrimSpace(strings.ToLower(slug))
		if slug == "" || slices.Contains(interests, slug) {
			continue
		}
		interests = append(interests, slug)
	}
	if len(interests) > MaxInterests {
		return ProfileInput{}, ErrInvalidInterests
	}
	return ProfileInput{
		FirstName: firstName,
		Birthdate: birthdate,
		Gender:    gender,
		Bio:       bio,
		JobTitle:  job,
		City:      city,
		Interests: interests,
	}, nil
}

// ValidatePreferences validates discovery and privacy preferences.
func ValidatePreferences(req UpdatePreferencesRequest) (Preferences, error) {
	interested := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		g = strings.TrimSpace(g)
		if !slices.Contains(Genders, g) {
			return Preferences{}, ErrInvalidPreferences
		}
		if !slices.Contains(interested, g) {
			interested = append(interested, g)
		}
	}
	if len(interested) == 0 {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.MaxDistanceKm < 1 || req.MaxDistanceKm > maxDistanceLimit {
		return Preferences{}, ErrInvalidPreferences
	}
	if req.IsDiscoverable == nil || req.ShowDistance == nil {
		return Preferences{}, ErrInvalidPreferences
	}
	return Preferences{
		InterestedIn:   interested,
		AgeMin:         req.AgeMin,
		AgeMax:         req.AgeMax,
		MaxDistanceKm:  req.MaxDistanceKm,
		IsDiscoverable: *req.IsDiscoverable,
		ShowDistance:   *req.ShowDistance,
	}, nil
}

func validFirstName(name string) bool {
	n := utf8.RuneCountInString(name)
	if n < 1 || n > maxFirstNameLen {
		return false
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || r == ' ' || r == '-' || r == '\'' || r == '’') {
			return false
		}
	}
	return unicode.IsLetter([]rune(name)[0])
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// cleanText trims, drops control characters (keeping newlines when allowed,
// with at most two in a row) and enforces a maximum length in runes.
func cleanText(s string, max int, multiline bool) (string, bool) {
	var b strings.Builder
	newlines := 0
	for _, r := range strings.TrimSpace(s) {
		if r == '\n' && multiline {
			newlines++
			if newlines <= 2 {
				b.WriteRune(r)
			}
			continue
		}
		if unicode.IsControl(r) {
			if r == '\t' || r == '\n' || r == '\r' {
				b.WriteRune(' ')
			}
			continue
		}
		newlines = 0
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if !multiline {
		out = collapseSpaces(out)
	}
	return out, utf8.RuneCountInString(out) <= max
}

func nonNil[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}
