// Package geo holds the privacy-preserving location helpers: coordinates are
// snapped to a coarse grid before storage and distances are only ever
// exposed as rounded kilometres.
package geo

import "math"

const earthRadiusKm = 6371.0

// gridStep is 0.01° (~1.1 km of latitude). Storing snapped coordinates means
// the database never holds a precise position.
const gridStep = 0.01

// Snap rounds a coordinate to the storage grid.
func Snap(v float64) float64 {
	return math.Round(v/gridStep) * gridStep
}

// ValidCoordinates reports whether lat/lng are finite and within range.
func ValidCoordinates(lat, lng float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) {
		return false
	}
	return lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// HaversineKm returns the great-circle distance between two points.
func HaversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusKm * math.Asin(math.Min(1, math.Sqrt(a)))
}

// ApproxKm converts a raw distance to the value shown to users: whole
// kilometres, never below 1, and coarser (5 km steps) beyond 10 km so that
// repeated measurements cannot be used to triangulate someone.
func ApproxKm(d float64) int {
	if math.IsNaN(d) || d < 1 {
		return 1
	}
	if d <= 10 {
		return int(math.Round(d))
	}
	return int(math.Round(d/5) * 5)
}

// HaversineSQL computes the distance in km between (lat1,lng1) and
// (lat2,lng2) SQL expressions.
func HaversineSQL(lat1, lng1, lat2, lng2 string) string {
	return "(2 * 6371 * asin(least(1, sqrt(" +
		"power(sin(radians(" + lat2 + " - " + lat1 + ") / 2), 2) + " +
		"cos(radians(" + lat1 + ")) * cos(radians(" + lat2 + ")) * " +
		"power(sin(radians(" + lng2 + " - " + lng1 + ") / 2), 2)))))"
}
