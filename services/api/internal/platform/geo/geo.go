// Package geo contains the location privacy rules: coordinates are coarsened
// before storage and distances are only ever exposed as rounded kilometres.
package geo

import "math"

const earthRadiusKm = 6371.0

// RoundCoordinate keeps two decimals (about 1.1 km of latitude), which is
// precise enough for matching by distance but never reveals an address.
func RoundCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

// ValidCoordinates reports whether lat/lng are finite and within range.
func ValidCoordinates(lat, lng float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) {
		return false
	}
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// DistanceKm returns the great-circle distance between two points.
func DistanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return earthRadiusKm * 2 * math.Asin(math.Min(1, math.Sqrt(a)))
}

// DisplayDistanceKm rounds a distance for display: whole kilometres, at least 1,
// and coarser buckets beyond 10 km and 50 km so repeated queries cannot be used
// to triangulate someone.
func DisplayDistanceKm(km float64) int {
	switch {
	case km < 1.5:
		return 1
	case km < 10:
		return int(math.Round(km))
	case km < 50:
		return int(math.Round(km/5) * 5)
	default:
		return int(math.Round(km/10) * 10)
	}
}
