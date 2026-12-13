// Package geo holds the privacy-preserving location helpers.
package geo

import "math"

const earthRadiusKm = 6371.0

// RoundCoordinate reduces precision to 2 decimals (~1.1 km). Exact device
// coordinates are never stored.
func RoundCoordinate(v float64) float64 {
	return math.Round(v*100) / 100
}

// ValidCoordinates reports whether lat/lon are finite and in range.
func ValidCoordinates(lat, lon float64) bool {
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

// ApproximateDistanceKm buckets a distance so it cannot be used to
// triangulate someone: anything under 2 km is reported as 1 ("less than
// 2 km"), up to 10 km is rounded to the km, beyond that to 5 km steps.
func ApproximateDistanceKm(km float64) int {
	switch {
	case km < 2:
		return 1
	case km < 10:
		return int(math.Round(km))
	default:
		return int(math.Round(km/5) * 5)
	}
}

// HaversineSQL returns a SQL expression computing the distance in km between
// two coordinate column pairs. Arguments must be trusted column references.
func HaversineSQL(lat1, lon1, lat2, lon2 string) string {
	return "(2 * 6371 * asin(LEAST(1, sqrt(" +
		"power(sin(radians(" + lat2 + " - " + lat1 + ") / 2), 2) + " +
		"cos(radians(" + lat1 + ")) * cos(radians(" + lat2 + ")) * " +
		"power(sin(radians(" + lon2 + " - " + lon1 + ") / 2), 2)))))"
}
