package geo

import (
	"math"

	"github.com/pkg/errors"
)

const (
	EarthRadiusMeters = 6371008.8

	MetersPerDegreeLatitude = math.Pi * EarthRadiusMeters / 180.0

	MaxMercatorLatitude = 85.05112878
)

var ErrInvalidCoordinate = errors.New("latitude or longitude is out of range")

func HaversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	phi1 := toRadians(lat1)
	phi2 := toRadians(lat2)
	dPhi := toRadians(lat2 - lat1)
	dLambda := toRadians(lon2 - lon1)
	a := math.Sin(dPhi/2)*math.Sin(dPhi/2) + math.Cos(phi1)*math.Cos(phi2)*math.Sin(dLambda/2)*math.Sin(dLambda/2)
	return 2 * EarthRadiusMeters * math.Asin(math.Min(1, math.Sqrt(a)))
}

func MetersPerDegreeLongitude(latitude float64) float64 {
	return MetersPerDegreeLatitude * math.Cos(toRadians(latitude))
}

func NormalizeLongitude(longitude float64) float64 {
	lon := math.Mod(longitude+180.0, 360.0)
	if lon < 0 {
		lon += 360.0
	}
	return lon - 180.0
}

func IsValidCoordinate(latitude, longitude float64) bool {
	return !math.IsNaN(latitude) && !math.IsNaN(longitude) &&
		!math.IsInf(latitude, 0) && !math.IsInf(longitude, 0) &&
		latitude >= -90 && latitude <= 90 && longitude >= -180 && longitude <= 180
}

func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180.0
}
