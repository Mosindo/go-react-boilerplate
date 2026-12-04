// Package geo contains the privacy-preserving location helpers.
package geo

import "math"

const earthRadiusKm = 6371.0

// CoarsenDegrees is the grid applied to stored coordinates (~1.1 km of
// latitude). Exact GPS positions are never persisted.
const CoarsenDegrees = 0.01

// Coarsen snaps a coordinate pair to the storage grid.
func Coarsen(lat, lon float64) (float64, float64) {
	return math.Round(lat/CoarsenDegrees) * CoarsenDegrees, math.Round(lon/CoarsenDegrees) * CoarsenDegrees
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

// ApproxDistanceKm turns a precise distance into the value shown to users:
// 5 km buckets with a 5 km floor ("less than 5 km"). Together with coordinate
// coarsening, the location-update rate limit and hiding distances beyond the
// viewer's search radius, this makes trilateration slow and imprecise.
func ApproxDistanceKm(km float64) int {
	if km < 5 {
		return 5
	}
	return int(math.Round(km/5) * 5)
}

// LatitudeDelta returns the latitude span covering radiusKm, used for an
// index-friendly bounding-box pre-filter.
func LatitudeDelta(radiusKm float64) float64 {
	return radiusKm / 111.0
}

// ValidCoordinates rejects out-of-range or NaN values.
func ValidCoordinates(lat, lon float64) bool {
	return !math.IsNaN(lat) && !math.IsNaN(lon) && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}
