package redis

import (
	"context"
	"strconv"

	goredis "github.com/redis/go-redis/v9"
)

const (
	// AvailableDriversKey holds only drivers that are online and free.
	// Matching searches this index.
	AvailableDriversKey = "drivers:available"

	// DriverLocationsKey holds the last known location of every online driver
	// (free or on a trip), for tracking and for re-adding a driver to the
	// available index after a trip.
	DriverLocationsKey = "drivers:locations"
)

func member(driverID uint) string {
	return strconv.FormatUint(uint64(driverID), 10)
}

// SetDriverLocation records a driver's latest position.
func SetDriverLocation(
	ctx context.Context,
	client *goredis.Client,
	driverID uint,
	latitude float64,
	longitude float64,
) error {
	return client.GeoAdd(ctx, DriverLocationsKey, &goredis.GeoLocation{
		Name:      member(driverID),
		Longitude: longitude,
		Latitude:  latitude,
	}).Err()
}

// AddAvailableDriver puts a driver in the matching index.
func AddAvailableDriver(
	ctx context.Context,
	client *goredis.Client,
	driverID uint,
	latitude float64,
	longitude float64,
) error {
	return client.GeoAdd(ctx, AvailableDriversKey, &goredis.GeoLocation{
		Name:      member(driverID),
		Longitude: longitude,
		Latitude:  latitude,
	}).Err()
}

// RemoveAvailableDriver takes a driver out of the matching index
// (busy, offline or stale entry).
func RemoveAvailableDriver(
	ctx context.Context,
	client *goredis.Client,
	driverID uint,
) error {
	return client.ZRem(ctx, AvailableDriversKey, member(driverID)).Err()
}

// RemoveDriverLocation removes every trace of the driver (used when going offline).
func RemoveDriverLocation(
	ctx context.Context,
	client *goredis.Client,
	driverID uint,
) error {
	if err := client.ZRem(ctx, AvailableDriversKey, member(driverID)).Err(); err != nil {
		return err
	}
	return client.ZRem(ctx, DriverLocationsKey, member(driverID)).Err()
}

// GetDriverLocation returns the last known position, or nil when unknown.
func GetDriverLocation(
	ctx context.Context,
	client *goredis.Client,
	driverID uint,
) (*goredis.GeoPos, error) {
	positions, err := client.GeoPos(ctx, DriverLocationsKey, member(driverID)).Result()
	if err != nil {
		return nil, err
	}
	if len(positions) == 0 || positions[0] == nil {
		return nil, nil
	}
	return positions[0], nil
}

// FindNearbyDrivers searches the available index, nearest first.
func FindNearbyDrivers(
	ctx context.Context,
	client *goredis.Client,
	latitude float64,
	longitude float64,
	radiusKm float64,
	limit int,
) ([]goredis.GeoLocation, error) {

	return client.GeoSearchLocation(
		ctx,
		AvailableDriversKey,
		&goredis.GeoSearchLocationQuery{
			GeoSearchQuery: goredis.GeoSearchQuery{
				Longitude:  longitude,
				Latitude:   latitude,
				Radius:     radiusKm,
				RadiusUnit: "km",
				Sort:       "ASC",
				Count:      limit,
			},
			WithDist:  true,
			WithCoord: true,
		},
	).Result()
}

// CountAvailableDrivers returns how many drivers are in the matching index.
func CountAvailableDrivers(ctx context.Context, client *goredis.Client) (int64, error) {
	return client.ZCard(ctx, AvailableDriversKey).Result()
}
