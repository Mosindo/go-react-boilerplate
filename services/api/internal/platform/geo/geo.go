// Package geo holds the location privacy rules of the product.
package geo

import "math"

const earthRadiusKm = 6371.0

// RoundCoordinate reduces precision to 2 decimals (about 1.1 km) before any
// storage, so exact positions are never persisted.
func RoundCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

// ValidCoordinates reports whether lat/lng are within range.
func ValidCoordinates(lat, lng float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lng) && lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// DistanceKm returns the great-circle distance between two points.
func DistanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return earthRadiusKm * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// DisplayDistanceKm turns a raw distance into the approximate value shown to
// other users: never below 2 km and coarse buckets (2, 5, 10, then steps of
// 5 or 10 km), which, with rounded storage and rate-limited location updates,
// makes trilateration of someone's position impractical.
func DisplayDistanceKm(km float64) int {
	switch {
	case km < 2:
		return 2
	case km < 5:
		return 5
	case km < 10:
		return 10
	case km < 50:
		return int(math.Ceil(km/5) * 5)
	default:
		return int(math.Ceil(km/10) * 10)
	}
}
