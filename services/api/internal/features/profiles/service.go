package profiles

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrProfileNotFound    = errors.New("profile not found")
	ErrInvalidFirstName   = errors.New("first name must contain 1 to 40 letters")
	ErrInvalidBirthdate   = errors.New("birthdate must be a valid YYYY-MM-DD date")
	ErrTooYoung           = errors.New("you must be at least 18 years old")
	ErrInvalidGender      = errors.New("invalid gender")
	ErrInvalidGoal        = errors.New("invalid relationship goal")
	ErrBioTooLong         = errors.New("bio must be at most 500 characters")
	ErrJobTooLong         = errors.New("job title must be at most 60 characters")
	ErrCityTooLong        = errors.New("city must be at most 80 characters")
	ErrTooManyInterests   = errors.New("at most 10 interests")
	ErrUnknownInterest    = errors.New("unknown interest")
	ErrInvalidPreferences = errors.New("invalid preferences")
	ErrInvalidLocation    = errors.New("invalid coordinates")
	ErrNothingToUpdate    = errors.New("nothing to update")
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

func (s *Service) Get(ctx context.Context, userID string) (Profile, error) {
	return s.repo.GetProfile(ctx, userID)
}

// Upsert creates the profile on first call (onboarding) and updates it later.
// The birthdate is fixed at creation so the declared age cannot be gamed.
func (s *Service) Upsert(ctx context.Context, userID string, in ProfileInput) (Profile, error) {
	clean, birthdate, err := ValidateProfileInput(in, s.now())
	if err != nil {
		return Profile{}, err
	}
	if err := s.repo.UpsertProfile(ctx, userID, clean, birthdate); err != nil {
		return Profile{}, err
	}
	return s.repo.GetProfile(ctx, userID)
}

func (s *Service) GetPreferences(ctx context.Context, userID string) (Preferences, error) {
	return s.repo.GetPreferences(ctx, userID)
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req PreferencesRequest) (Preferences, error) {
	current, err := s.repo.GetPreferences(ctx, userID)
	if err != nil {
		return Preferences{}, err
	}
	next := Preferences{
		InterestedIn:   NormalizeGenders(req.InterestedIn),
		MinAge:         req.MinAge,
		MaxAge:         req.MaxAge,
		MaxDistanceKm:  req.MaxDistanceKm,
		NotifyMatches:  current.NotifyMatches,
		NotifyMessages: current.NotifyMessages,
	}
	if req.NotifyMatches != nil {
		next.NotifyMatches = *req.NotifyMatches
	}
	if req.NotifyMessages != nil {
		next.NotifyMessages = *req.NotifyMessages
	}
	if err := ValidatePreferences(next); err != nil {
		return Preferences{}, err
	}
	if err := s.repo.UpdatePreferences(ctx, userID, next); err != nil {
		return Preferences{}, err
	}
	return next, nil
}

func (s *Service) UpdatePrivacy(ctx context.Context, userID string, req PrivacyRequest) (Profile, error) {
	if req.IsVisible == nil && req.HideDistance == nil {
		return Profile{}, ErrNothingToUpdate
	}
	if err := s.repo.UpdatePrivacy(ctx, userID, req.IsVisible, req.HideDistance); err != nil {
		return Profile{}, err
	}
	return s.repo.GetProfile(ctx, userID)
}

// UpdateLocation stores coordinates rounded to two decimals (~1 km) so the
// exact position of a member is never persisted.
func (s *Service) UpdateLocation(ctx context.Context, userID string, req LocationRequest) error {
	if req.Latitude == nil || req.Longitude == nil {
		return ErrInvalidLocation
	}
	lat, lon := *req.Latitude, *req.Longitude
	if math.IsNaN(lat) || math.IsNaN(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return ErrInvalidLocation
	}
	return s.repo.UpdateLocation(ctx, userID, CoarsenCoordinate(lat), CoarsenCoordinate(lon))
}

func (s *Service) ClearLocation(ctx context.Context, userID string) error {
	return s.repo.ClearLocation(ctx, userID)
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// GetCard returns another member's public profile when the viewer may see it.
func (s *Service) GetCard(ctx context.Context, viewerID, targetID string) (Card, error) {
	ok, err := s.repo.CanView(ctx, viewerID, targetID)
	if err != nil {
		return Card{}, err
	}
	if !ok {
		return Card{}, ErrProfileNotFound
	}
	cards, err := s.repo.LoadCards(ctx, viewerID, []string{targetID})
	if err != nil {
		return Card{}, err
	}
	if len(cards) == 0 {
		return Card{}, ErrProfileNotFound
	}
	return cards[0], nil
}

// LoadCards exposes batch card loading to other features (discovery, chat).
func (s *Service) LoadCards(ctx context.Context, viewerID string, userIDs []string) ([]Card, error) {
	return s.repo.LoadCards(ctx, viewerID, userIDs)
}

func (s *Service) FirstName(ctx context.Context, userID string) (string, error) {
	return s.repo.FirstName(ctx, userID)
}

// ---- Pure business rules (unit tested) ----

// ValidateProfileInput trims and validates profile fields.
func ValidateProfileInput(in ProfileInput, now time.Time) (ProfileInput, time.Time, error) {
	out := ProfileInput{
		FirstName:        collapseSpaces(in.FirstName),
		Gender:           strings.TrimSpace(in.Gender),
		Bio:              strings.TrimSpace(in.Bio),
		JobTitle:         collapseSpaces(in.JobTitle),
		City:             collapseSpaces(in.City),
		RelationshipGoal: strings.TrimSpace(in.RelationshipGoal),
	}
	if !validFirstName(out.FirstName) {
		return ProfileInput{}, time.Time{}, ErrInvalidFirstName
	}
	birthdate, err := time.Parse("2006-01-02", strings.TrimSpace(in.Birthdate))
	if err != nil {
		return ProfileInput{}, time.Time{}, ErrInvalidBirthdate
	}
	age := AgeAt(birthdate, now)
	if age < MinAge {
		return ProfileInput{}, time.Time{}, ErrTooYoung
	}
	if age > 120 {
		return ProfileInput{}, time.Time{}, ErrInvalidBirthdate
	}
	if !slices.Contains(Genders, out.Gender) {
		return ProfileInput{}, time.Time{}, ErrInvalidGender
	}
	if out.RelationshipGoal == "" {
		out.RelationshipGoal = "unsure"
	}
	if !slices.Contains(RelationshipGoals, out.RelationshipGoal) {
		return ProfileInput{}, time.Time{}, ErrInvalidGoal
	}
	if utf8.RuneCountInString(out.Bio) > 500 {
		return ProfileInput{}, time.Time{}, ErrBioTooLong
	}
	if utf8.RuneCountInString(out.JobTitle) > 60 {
		return ProfileInput{}, time.Time{}, ErrJobTooLong
	}
	if utf8.RuneCountInString(out.City) > 80 {
		return ProfileInput{}, time.Time{}, ErrCityTooLong
	}
	seen := make(map[int]struct{}, len(in.InterestIDs))
	out.InterestIDs = make([]int, 0, len(in.InterestIDs))
	for _, id := range in.InterestIDs {
		if id <= 0 || id > math.MaxInt16 {
			return ProfileInput{}, time.Time{}, ErrUnknownInterest
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out.InterestIDs = append(out.InterestIDs, id)
	}
	if len(out.InterestIDs) > MaxInterests {
		return ProfileInput{}, time.Time{}, ErrTooManyInterests
	}
	return out, birthdate, nil
}

func ValidatePreferences(p Preferences) error {
	if len(p.InterestedIn) == 0 {
		return ErrInvalidPreferences
	}
	for _, g := range p.InterestedIn {
		if !slices.Contains(Genders, g) {
			return ErrInvalidPreferences
		}
	}
	if p.MinAge < MinAge || p.MaxAge > MaxAge || p.MinAge > p.MaxAge {
		return ErrInvalidPreferences
	}
	if p.MaxDistanceKm < 1 || p.MaxDistanceKm > MaxDistanceKm {
		return ErrInvalidPreferences
	}
	return nil
}

// NormalizeGenders trims, deduplicates and sorts gender values.
func NormalizeGenders(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out
}

// AgeAt returns the age in full years at instant now.
func AgeAt(birthdate, now time.Time) int {
	y1, m1, d1 := birthdate.Date()
	y2, m2, d2 := now.Date()
	age := y2 - y1
	if m2 < m1 || (m2 == m1 && d2 < d1) {
		age--
	}
	return age
}

// CoarsenCoordinate rounds to 2 decimals (~1.1 km at the equator).
func CoarsenCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

// ApproximateDistance blurs distances so they cannot be used to triangulate
// someone: at least 1 km, 1 km steps up to 10 km, then 5 km steps.
func ApproximateDistance(km float64) int {
	switch {
	case km <= 1:
		return 1
	case km <= 10:
		return int(math.Round(km))
	default:
		return int(math.Round(km/5) * 5)
	}
}

func validFirstName(name string) bool {
	n := utf8.RuneCountInString(name)
	if n < 1 || n > 40 {
		return false
	}
	hasLetter := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case r == ' ' || r == '-' || r == '\'' || r == '’' || r == '.':
		case unicode.Is(unicode.Mn, r): // combining accents
		default:
			return false
		}
	}
	return hasLetter
}

func collapseSpaces(v string) string {
	return strings.Join(strings.Fields(v), " ")
}
