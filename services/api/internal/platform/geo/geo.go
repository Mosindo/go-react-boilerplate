// Package geo contains the privacy-preserving location helpers: coordinates
// are coarsened before storage and distances are only exposed approximately.
package geo

import (
	"math"
	"time"
)

const earthRadiusKm = 6371.0

// CoarsenDecimals keeps 2 decimals (~1.1 km), enough for "km away" matching
// while never storing a precise position.
const CoarsenDecimals = 2

func Coarsen(value float64) float64 {
	factor := math.Pow(10, CoarsenDecimals)
	return math.Round(value*factor) / factor
}

func ValidCoordinates(lat, lng float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lng) && lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180
}

// HaversineKm returns the great-circle distance between two points.
func HaversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	toRad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat := toRad(lat2 - lat1)
	dLng := toRad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthRadiusKm * math.Asin(math.Min(1, math.Sqrt(a)))
}

// ApproximateKm rounds a distance for display: never below 1 km (coordinates
// are coarse anyway), 1 km steps up to 10 km, then 5 km steps.
func ApproximateKm(distance float64) int {
	switch {
	case distance < 1.5:
		return 1
	case distance < 10:
		return int(math.Round(distance))
	default:
		return int(math.Round(distance/5) * 5)
	}
}

// Age returns the age in full years at the given instant.
func Age(birthdate, now time.Time) int {
	years := now.Year() - birthdate.Year()
	if now.Month() < birthdate.Month() || (now.Month() == birthdate.Month() && now.Day() < birthdate.Day()) {
		years--
	}
	return years
}
