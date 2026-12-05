package profiles

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	platformerrors "example.com/api/internal/platform/errors"
	"example.com/api/internal/platform/geo"
)

var (
	ErrInvalidFirstName   = platformerrors.Invalid("invalid_first_name", "first name must contain 1 to 40 letters")
	ErrInvalidBirthdate   = platformerrors.Invalid("invalid_birthdate", "birthdate must be a valid date (YYYY-MM-DD)")
	ErrUnderage           = platformerrors.Invalid("underage", "you must be at least 18 years old to use Braise")
	ErrBirthdateLocked    = platformerrors.Invalid("birthdate_locked", "birthdate cannot be changed once set")
	ErrInvalidGender      = platformerrors.Invalid("invalid_gender", "gender must be woman, man or nonbinary")
	ErrInvalidText        = platformerrors.Invalid("invalid_text", "text fields are too long or contain invalid characters")
	ErrInvalidInterests   = platformerrors.Invalid("invalid_interests", "unknown interest or more than 10 interests")
	ErrInvalidPreferences = platformerrors.Invalid("invalid_preferences", "invalid preferences: age between 18 and 99, distance between 1 and 500 km")
	ErrInvalidLocation    = platformerrors.Invalid("invalid_location", "invalid coordinates")
	ErrProfileRequired    = platformerrors.Invalid("profile_required", "create your profile first")
	ErrProfileNotFound    = platformerrors.NotFound("profile_not_found", "profile not found")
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

func (s *Service) Interests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

func (s *Service) MyProfile(ctx context.Context, userID string) (MyProfileResponse, error) {
	profile, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}
	prefs, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return MyProfileResponse{}, err
	}
	photos, err := s.repo.ListPhotos(ctx, []string{userID})
	if err != nil {
		return MyProfileResponse{}, err
	}

	resp := MyProfileResponse{
		Preferences: prefs,
		Settings:    Settings{Discoverable: true, ShowDistance: true},
		Photos:      s.mapPhotos(photos),
	}
	if profile != nil {
		resp.Profile = &OwnProfile{
			FirstName:   profile.FirstName,
			Birthdate:   profile.Birthdate.Format(time.DateOnly),
			Age:         geo.Age(profile.Birthdate, s.now()),
			Gender:      profile.Gender,
			Bio:         profile.Bio,
			JobTitle:    profile.JobTitle,
			City:        profile.City,
			Interests:   profile.Interests,
			HasLocation: profile.HasLocation,
		}
		resp.Settings = Settings{Discoverable: profile.Discoverable, ShowDistance: profile.ShowDistance}
	}
	resp.Onboarding = Onboarding{
		HasProfile:     profile != nil,
		HasPreferences: prefs != nil,
		HasPhoto:       len(photos) > 0,
	}
	resp.Onboarding.Complete = resp.Onboarding.HasProfile && resp.Onboarding.HasPreferences && resp.Onboarding.HasPhoto
	return resp, nil
}

func (s *Service) SaveProfile(ctx context.Context, userID string, in ProfileInput) error {
	firstName, err := cleanLine(in.FirstName, MaxFirstName)
	if err != nil || firstName == "" || !validName(firstName) {
		return ErrInvalidFirstName
	}
	birthdate, err := time.Parse(time.DateOnly, strings.TrimSpace(in.Birthdate))
	if err != nil {
		return ErrInvalidBirthdate
	}
	age := geo.Age(birthdate, s.now())
	if age < MinAge {
		return ErrUnderage
	}
	if age > 110 {
		return ErrInvalidBirthdate
	}
	if !validGender(in.Gender) {
		return ErrInvalidGender
	}
	bio, err := cleanMultiline(in.Bio, MaxBio)
	if err != nil {
		return err
	}
	jobTitle, err := cleanLine(in.JobTitle, MaxJobTitle)
	if err != nil {
		return err
	}
	city, err := cleanLine(in.City, MaxCity)
	if err != nil {
		return err
	}

	slugs := uniqueStrings(in.Interests)
	if len(slugs) > MaxInterests {
		return ErrInvalidInterests
	}
	var ids []int16
	if len(slugs) > 0 {
		ids, err = s.repo.ResolveInterestIDs(ctx, slugs)
		if err != nil {
			return err
		}
		if len(ids) != len(slugs) {
			return ErrInvalidInterests
		}
	}

	existing, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return err
	}
	if existing != nil && !existing.Birthdate.Equal(birthdate) {
		return ErrBirthdateLocked
	}

	in.FirstName, in.Bio, in.JobTitle, in.City = firstName, bio, jobTitle, city
	return s.repo.UpsertProfile(ctx, userID, in, birthdate, ids)
}

func (s *Service) SavePreferences(ctx context.Context, userID string, in PreferencesInput) error {
	genders := uniqueStrings(in.InterestedIn)
	if len(genders) == 0 || len(genders) > 3 {
		return ErrInvalidPreferences
	}
	for _, g := range genders {
		if !validGender(g) {
			return ErrInvalidPreferences
		}
	}
	if in.AgeMin < MinAge || in.AgeMax > MaxAge || in.AgeMin > in.AgeMax ||
		in.MaxDistanceKm < 1 || in.MaxDistanceKm > MaxDistanceKm {
		return ErrInvalidPreferences
	}
	sort.Strings(genders)
	return s.repo.UpsertPreferences(ctx, userID, Preferences{
		InterestedIn:  genders,
		AgeMin:        in.AgeMin,
		AgeMax:        in.AgeMax,
		MaxDistanceKm: in.MaxDistanceKm,
	})
}

// SetLocation stores a coarsened position (~1 km). The precise coordinates
// sent by the device are discarded immediately.
func (s *Service) SetLocation(ctx context.Context, userID string, lat, lng float64) error {
	if !geo.ValidCoordinates(lat, lng) {
		return ErrInvalidLocation
	}
	cLat, cLng := geo.Coarsen(lat), geo.Coarsen(lng)
	return s.mapProfileMissing(s.repo.SetLocation(ctx, userID, &cLat, &cLng))
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	return s.mapProfileMissing(s.repo.SetLocation(ctx, userID, nil, nil))
}

func (s *Service) UpdateSettings(ctx context.Context, userID string, in SettingsInput) error {
	return s.mapProfileMissing(s.repo.UpdateSettings(ctx, userID, in.Discoverable, in.ShowDistance))
}

// IsComplete reports whether the member finished onboarding.
func (s *Service) IsComplete(ctx context.Context, userID string) (bool, error) {
	return s.repo.IsComplete(ctx, userID)
}

// ViewProfile returns another member's public card when allowed.
func (s *Service) ViewProfile(ctx context.Context, viewerID, targetID string) (Card, error) {
	if viewerID != targetID {
		ok, err := s.repo.CanView(ctx, viewerID, targetID)
		if err != nil {
			return Card{}, err
		}
		if !ok {
			return Card{}, ErrProfileNotFound
		}
	}
	cards, err := s.Cards(ctx, viewerID, []string{targetID})
	if err != nil {
		return Card{}, err
	}
	card, ok := cards[targetID]
	if !ok {
		return Card{}, ErrProfileNotFound
	}
	return card, nil
}

// Cards batch-loads public cards (2 queries whatever the number of users).
// Callers are responsible for visibility rules.
func (s *Service) Cards(ctx context.Context, viewerID string, userIDs []string) (map[string]Card, error) {
	result := make(map[string]Card, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	stored, err := s.repo.LoadCards(ctx, viewerID, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.repo.ListPhotos(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	photosByUser := make(map[string][]storedPhoto)
	for _, p := range photos {
		photosByUser[p.UserID] = append(photosByUser[p.UserID], p)
	}
	now := s.now()
	for _, c := range stored {
		card := Card{
			UserID:    c.UserID,
			FirstName: c.FirstName,
			Age:       geo.Age(c.Birthdate, now),
			Gender:    c.Gender,
			Bio:       c.Bio,
			JobTitle:  c.JobTitle,
			City:      c.City,
			Interests: c.Interests,
			Photos:    s.mapPhotos(photosByUser[c.UserID]),
			IsDemo:    c.IsDemo,
		}
		if c.DistanceKm != nil {
			approx := geo.ApproximateKm(*c.DistanceKm)
			card.DistanceKm = &approx
		}
		result[c.UserID] = card
	}
	return result, nil
}

func (s *Service) mapPhotos(stored []storedPhoto) []Photo {
	photos := make([]Photo, 0, len(stored))
	for _, p := range stored {
		photos = append(photos, Photo{ID: p.ID, URL: s.signer.URL(p.StorageKey), Width: p.Width, Height: p.Height, Position: p.Position})
	}
	return photos
}

func (s *Service) mapProfileMissing(err error) error {
	if errors.Is(err, errRepoNotFound) {
		return ErrProfileRequired
	}
	return err
}

func validGender(g string) bool {
	for _, v := range Genders {
		if g == v {
			return true
		}
	}
	return false
}

func validName(name string) bool {
	for _, r := range name {
		if !unicode.IsLetter(r) && r != ' ' && r != '-' && r != '\'' && r != '’' {
			return false
		}
	}
	return true
}

// cleanLine trims a single-line text field and rejects control characters.
func cleanLine(value string, max int) (string, error) {
	trimmed := strings.Join(strings.Fields(value), " ")
	if utf8.RuneCountInString(trimmed) > max {
		return "", ErrInvalidText
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			return "", ErrInvalidText
		}
	}
	return trimmed, nil
}

// cleanMultiline trims a free text field, keeps newlines (max 2 in a row).
func cleanMultiline(value string, max int) (string, error) {
	value = strings.ReplaceAll(strings.TrimSpace(value), "\r\n", "\n")
	for strings.Contains(value, "\n\n\n") {
		value = strings.ReplaceAll(value, "\n\n\n", "\n\n")
	}
	if utf8.RuneCountInString(value) > max {
		return "", ErrInvalidText
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' {
			return "", ErrInvalidText
		}
	}
	return value, nil
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
