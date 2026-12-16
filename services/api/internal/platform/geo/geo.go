// Package geo contains the privacy-preserving location helpers.
//
// Exact coordinates are never stored nor exposed: incoming positions are snapped
// to a ~1.1 km grid before persistence, and other users only ever see a rounded
// distance.
package geo

import "math"

const earthRadiusKm = 6371.0

// gridPrecision = 100 snaps coordinates to 0.01° (≈1.1 km in latitude).
const gridPrecision = 100.0

// Round snaps a coordinate to the storage grid.
func Round(v float64) float64 {
	return math.Round(v*gridPrecision) / gridPrecision
}

// Valid reports whether the pair is a plausible WGS84 coordinate.
func Valid(lat, lon float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lon) || math.IsInf(lat, 0) || math.IsInf(lon, 0) {
		return false
	}
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

// DistanceKm returns the great-circle distance between two points.
func DistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusKm * math.Asin(math.Min(1, math.Sqrt(a)))
}

// ApproxKm turns a precise distance into the coarse value shown to users:
// at least 1 km, rounded up, then to 5 km steps beyond 10 km.
func ApproxKm(distance float64) int {
	if math.IsNaN(distance) || distance < 1 {
		return 1
	}
	km := int(math.Ceil(distance))
	if km > 10 {
		km = int(math.Ceil(float64(km)/5) * 5)
	}
	return km
}
