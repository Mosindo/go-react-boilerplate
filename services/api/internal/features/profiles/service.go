package profiles

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// ValidationError carries a user-facing message about an invalid field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, message string) error { return &ValidationError{Field: field, Message: message} }

// URLSigner turns storage keys into short-lived URLs.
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

func (s *Service) Get(ctx context.Context, userID string) (ProfileResponse, error) {
	p, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return ProfileResponse{}, err
	}
	return s.toResponse(p), nil
}

func (s *Service) Update(ctx context.Context, userID string, in UpdateProfileInput) (ProfileResponse, error) {
	current, err := s.repo.GetProfile(ctx, userID)
	if err != nil {
		return ProfileResponse{}, err
	}
	write, err := s.mergeProfile(ctx, current, in)
	if err != nil {
		return ProfileResponse{}, err
	}
	if err := s.repo.SaveProfile(ctx, userID, write); err != nil {
		return ProfileResponse{}, err
	}
	return s.Get(ctx, userID)
}

func (s *Service) mergeProfile(ctx context.Context, current Profile, in UpdateProfileInput) (ProfileWrite, error) {
	w := ProfileWrite{
		FirstName: current.FirstName,
		Birthdate: current.Birthdate,
		Gender:    current.Gender,
		Bio:       current.Bio,
		JobTitle:  current.JobTitle,
		City:      current.City,
	}
	if in.FirstName != nil {
		name, _ := CleanText(*in.FirstName, MaxFirstNameRunes, false)
		if !ValidFirstName(name) {
			return w, invalid("firstName", "first name must be 1-40 letters")
		}
		w.FirstName = name
	}
	if in.Birthdate != nil {
		b, err := ParseBirthdate(*in.Birthdate, s.now())
		if err != nil {
			return w, err
		}
		w.Birthdate = &b
	}
	if in.Gender != nil {
		g := strings.TrimSpace(*in.Gender)
		if !IsGender(g) {
			return w, invalid("gender", "unsupported gender")
		}
		w.Gender = g
	}
	var ok bool
	if in.Bio != nil {
		if w.Bio, ok = CleanText(*in.Bio, MaxBioRunes, true); !ok {
			return w, invalid("bio", fmt.Sprintf("bio is limited to %d characters", MaxBioRunes))
		}
	}
	if in.JobTitle != nil {
		if w.JobTitle, ok = CleanText(*in.JobTitle, MaxJobTitleRunes, false); !ok {
			return w, invalid("jobTitle", fmt.Sprintf("job title is limited to %d characters", MaxJobTitleRunes))
		}
	}
	if in.City != nil {
		if w.City, ok = CleanText(*in.City, MaxCityRunes, false); !ok {
			return w, invalid("city", fmt.Sprintf("city is limited to %d characters", MaxCityRunes))
		}
	}
	if in.InterestIDs != nil {
		ids := dedupeInts(*in.InterestIDs)
		for _, id := range ids {
			if id <= 0 || id > math.MaxInt16 {
				return w, invalid("interestIds", "unknown interest")
			}
		}
		if len(ids) > MaxInterests {
			return w, invalid("interestIds", fmt.Sprintf("at most %d interests", MaxInterests))
		}
		if len(ids) > 0 {
			count, err := s.repo.CountInterests(ctx, ids)
			if err != nil {
				return w, err
			}
			if count != len(ids) {
				return w, invalid("interestIds", "unknown interest")
			}
		}
		w.InterestIDs = ids
	}
	return w, nil
}

func (s *Service) UpdatePreferences(ctx context.Context, userID string, req UpdatePreferencesRequest) (ProfileResponse, error) {
	prefs, err := ValidatePreferences(req)
	if err != nil {
		return ProfileResponse{}, err
	}
	if err := s.repo.SavePreferences(ctx, userID, prefs); err != nil {
		return ProfileResponse{}, err
	}
	return s.Get(ctx, userID)
}

func (s *Service) UpdateLocation(ctx context.Context, userID string, lat, lng float64) (ProfileResponse, error) {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return ProfileResponse{}, invalid("location", "coordinates out of range")
	}
	if err := s.repo.SaveLocation(ctx, userID, SnapCoordinate(lat), SnapCoordinate(lng)); err != nil {
		return ProfileResponse{}, err
	}
	return s.Get(ctx, userID)
}

func (s *Service) ListInterests(ctx context.Context) ([]Interest, error) {
	return s.repo.ListInterests(ctx)
}

// ParseBirthdate validates an ISO date and the 18-99 age rule.
func ParseBirthdate(raw string, now time.Time) (time.Time, error) {
	b, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, invalid("birthdate", "birthdate must be YYYY-MM-DD")
	}
	age := Age(b, now)
	if age < MinAge {
		return time.Time{}, invalid("birthdate", "you must be at least 18 years old")
	}
	if age > MaxAge {
		return time.Time{}, invalid("birthdate", "invalid birthdate")
	}
	return b, nil
}

// ValidatePreferences normalises and checks discovery preferences.
func ValidatePreferences(req UpdatePreferencesRequest) (Preferences, error) {
	seen := map[string]bool{}
	genders := make([]string, 0, len(req.InterestedIn))
	for _, g := range req.InterestedIn {
		g = strings.TrimSpace(g)
		if !IsGender(g) {
			return Preferences{}, invalid("interestedIn", "unsupported gender")
		}
		if !seen[g] {
			seen[g] = true
			genders = append(genders, g)
		}
	}
	if len(genders) == 0 {
		return Preferences{}, invalid("interestedIn", "choose at least one option")
	}
	sort.Strings(genders)
	if req.AgeMin < MinAge || req.AgeMax > MaxAge || req.AgeMin > req.AgeMax {
		return Preferences{}, invalid("ageRange", "age range must be within 18-99")
	}
	if req.MaxDistanceKm < MinDistanceKm || req.MaxDistanceKm > MaxDistanceKm {
		return Preferences{}, invalid("maxDistanceKm", "distance must be within 1-300 km")
	}
	if req.ShowDistance == nil || req.Discoverable == nil {
		return Preferences{}, invalid("preferences", "missing privacy settings")
	}
	return Preferences{
		InterestedIn:  genders,
		AgeMin:        req.AgeMin,
		AgeMax:        req.AgeMax,
		MaxDistanceKm: req.MaxDistanceKm,
		ShowDistance:  *req.ShowDistance,
		Discoverable:  *req.Discoverable,
	}, nil
}

// MissingFields lists what prevents the profile from being shown.
func MissingFields(p Profile) []string {
	missing := []string{}
	if p.FirstName == "" {
		missing = append(missing, "firstName")
	}
	if p.Birthdate == nil {
		missing = append(missing, "birthdate")
	}
	if p.Gender == "" {
		missing = append(missing, "gender")
	}
	if len(p.Preferences.InterestedIn) == 0 {
		missing = append(missing, "interestedIn")
	}
	if len(p.Photos) == 0 {
		missing = append(missing, "photos")
	}
	if !p.HasLocation {
		missing = append(missing, "location")
	}
	return missing
}

func (s *Service) toResponse(p Profile) ProfileResponse {
	resp := ProfileResponse{
		UserID:            p.UserID,
		FirstName:         p.FirstName,
		Bio:               p.Bio,
		JobTitle:          p.JobTitle,
		City:              p.City,
		HasLocation:       p.HasLocation,
		LocationUpdatedAt: p.LocationUpdatedAt,
		IsComplete:        p.IsComplete,
		UnderReview:       p.UnderReview,
		Missing:           MissingFields(p),
		Photos:            make([]PhotoResponse, 0, len(p.Photos)),
		Interests:         p.Interests,
		Preferences:       p.Preferences,
	}
	if resp.Interests == nil {
		resp.Interests = []Interest{}
	}
	if resp.Preferences.InterestedIn == nil {
		resp.Preferences.InterestedIn = []string{}
	}
	if p.Birthdate != nil {
		formatted := p.Birthdate.Format("2006-01-02")
		age := Age(*p.Birthdate, s.now())
		resp.Birthdate = &formatted
		resp.Age = &age
	}
	if p.Gender != "" {
		g := p.Gender
		resp.Gender = &g
	}
	for _, ph := range p.Photos {
		resp.Photos = append(resp.Photos, PhotoResponse{
			ID: ph.ID, URL: s.signer.URL(ph.StorageKey), Width: ph.Width, Height: ph.Height, Position: ph.Position,
		})
	}
	return resp
}

func dedupeInts(values []int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// IsValidation reports whether err is a ValidationError.
func IsValidation(err error) (*ValidationError, bool) {
	var v *ValidationError
	ok := errors.As(err, &v)
	return v, ok
}
