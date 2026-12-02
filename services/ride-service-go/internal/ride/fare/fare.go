// Package fare estimates trip distance and price.
package fare

import "math"

const (
	earthRadiusKm = 6371.0

	BaseFare    = 50.0 // flat booking charge
	PerKmRate   = 12.0 // charge per km
	MinimumFare = 80.0
)

// DistanceKm returns the great-circle (haversine) distance between two points.
func DistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	toRad := func(deg float64) float64 { return deg * math.Pi / 180 }

	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRad(lat1))*math.Cos(toRad(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	return earthRadiusKm * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// Estimate prices a trip of the given distance, rounded to 2 decimals.
func Estimate(distanceKm float64) float64 {
	price := BaseFare + PerKmRate*distanceKm
	if price < MinimumFare {
		price = MinimumFare
	}
	return Round2(price)
}

func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}
