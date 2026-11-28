package profiles

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Product rules shared by profiles, discovery and matching.
const (
	MinAge            = 18
	MaxAge            = 99
	MaxInterests      = 10
	MaxPhotos         = 6
	MaxFirstNameRunes = 40
	MaxBioRunes       = 500
	MaxJobTitleRunes  = 60
	MaxCityRunes      = 60
	MinDistanceKm     = 1
	MaxDistanceKm     = 300
	// Coordinates are snapped to a 0.01° grid (~1.1 km) before storage so the
	// server never keeps a precise position.
	coordinateGrid = 0.01
)

var Genders = []string{"woman", "man", "nonbinary"}

// IsGender reports whether g is a supported gender value.
func IsGender(g string) bool {
	for _, candidate := range Genders {
		if candidate == g {
			return true
		}
	}
	return false
}

// Age returns the age in full years at `now`.
func Age(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}

// SnapCoordinate rounds a coordinate onto the privacy grid.
func SnapCoordinate(v float64) float64 {
	return math.Round(v/coordinateGrid) * coordinateGrid
}

// DistanceKm is the haversine distance between two points (mirrors the SQL
// distance_km function).
func DistanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusKm * math.Asin(math.Sqrt(a))
}

// DisplayDistanceKm turns an exact distance into the coarse value shown to
// other users: never below 1 km, whole kilometres up to 10 km, then 5 km
// buckets. Combined with grid snapping this defeats precise trilateration.
func DisplayDistanceKm(km float64) int {
	if km <= 1 {
		return 1
	}
	if km <= 10 {
		return int(math.Ceil(km))
	}
	return int(math.Ceil(km/5) * 5)
}

// BoundingBox returns lat/lng deltas enclosing a radius, used to prefilter
// candidates with an index before computing exact distances.
func BoundingBox(lat float64, radiusKm float64) (dLat, dLng float64) {
	dLat = radiusKm / 111.0
	cos := math.Cos(lat * math.Pi / 180)
	if cos < 0.01 {
		return dLat, 180
	}
	dLng = radiusKm / (111.32 * cos)
	if dLng > 180 {
		dLng = 180
	}
	return dLat, dLng
}

// CleanText trims, collapses control characters and enforces a rune limit.
func CleanText(value string, maxRunes int, multiline bool) (string, bool) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(value) {
		if r == '\n' && multiline {
			b.WriteRune(r)
			continue
		}
		if unicode.IsControl(r) {
			b.WriteRune(' ')
			continue
		}
		b.WriteRune(r)
	}
	cleaned := strings.TrimSpace(b.String())
	if multiline {
		for strings.Contains(cleaned, "\n\n\n") {
			cleaned = strings.ReplaceAll(cleaned, "\n\n\n", "\n\n")
		}
	}
	return cleaned, utf8.RuneCountInString(cleaned) <= maxRunes
}

// ValidFirstName accepts letters (any script), spaces, hyphens and apostrophes.
func ValidFirstName(name string) bool {
	if name == "" || utf8.RuneCountInString(name) > MaxFirstNameRunes {
		return false
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || r == ' ' || r == '-' || r == '\'' || r == '’' || unicode.Is(unicode.Mn, r)) {
			return false
		}
	}
	return true
}
