// Package geo holds the privacy-preserving location helpers.
//
// Exact coordinates never reach the database: they are snapped to a grid of
// GridStepDegrees (~1.1 km in latitude) before storage, and distances shown to
// other users are rounded to whole kilometres with a floor of MinDisplayKm.
package geo

import "math"

const (
	GridStepDegrees = 0.01
	MinDisplayKm    = 1
	earthRadiusKm   = 6371.0
)

// Snap rounds a coordinate pair to the storage grid.
func Snap(lat, lng float64) (float64, float64) {
	return roundTo(lat, GridStepDegrees), roundTo(lng, GridStepDegrees)
}

// Valid reports whether the pair is a plausible WGS84 coordinate.
func Valid(lat, lng float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) {
		return false
	}
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// DistanceKm returns the great-circle distance between two points.
func DistanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusKm * math.Asin(math.Min(1, math.Sqrt(a)))
}

// DisplayKm converts a raw distance into the approximate value shown to users.
func DisplayKm(km float64) int {
	rounded := int(math.Round(km))
	if rounded < MinDisplayKm {
		return MinDisplayKm
	}
	return rounded
}

func roundTo(v, step float64) float64 {
	return math.Round(v/step) * step
}

func toRad(deg float64) float64 {
	return deg * math.Pi / 180
}
