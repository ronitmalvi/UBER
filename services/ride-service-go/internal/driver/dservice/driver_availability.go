package dservice

import (
	"context"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/redis"
)

// GoOnline marks the driver online and free. If a location was reported
// earlier, the driver becomes matchable right away; otherwise after the
// first location update.
func (s *DriverService) GoOnline(
	ctx context.Context,
	driverID uint,
) error {
	driver, err := s.repo.GetByID(driverID)
	if err != nil {
		return err
	}

	driver.IsOnline = true
	driver.IsAvailable = true

	if err := s.repo.Update(driver); err != nil {
		return err
	}

	pos, err := redis.GetDriverLocation(ctx, s.redisClient, driverID)
	if err != nil || pos == nil {
		return err
	}

	return redis.AddAvailableDriver(ctx, s.redisClient, driverID, pos.Latitude, pos.Longitude)
}

func (s *DriverService) GoOffline(
	ctx context.Context,
	driverID uint,
) error {
	driver, err := s.repo.GetByID(driverID)
	if err != nil {
		return err
	}

	driver.IsOnline = false
	driver.IsAvailable = false

	if err := s.repo.Update(driver); err != nil {
		return err
	}

	return redis.RemoveDriverLocation(ctx, s.redisClient, driverID)
}

// Reserve atomically takes a free driver for a ride and removes them from
// the matching index. It returns false if the driver was no longer free.
func (s *DriverService) Reserve(ctx context.Context, driverID uint) (bool, error) {
	ok, err := s.repo.TryReserve(driverID)
	if err != nil {
		return false, err
	}

	// Either we just reserved the driver, or the index entry was stale.
	// In both cases the driver must not stay in the available index.
	if err := redis.RemoveAvailableDriver(ctx, s.redisClient, driverID); err != nil {
		return ok, err
	}

	return ok, nil
}

// MarkAvailable frees a driver after a trip ends or is cancelled and puts
// them back in the matching index at their last known location.
func (s *DriverService) MarkAvailable(ctx context.Context, driverID uint) error {
	released, err := s.repo.Release(driverID)
	if err != nil {
		return err
	}
	if !released {
		// Driver went offline meanwhile; nothing to re-index.
		return nil
	}

	pos, err := redis.GetDriverLocation(ctx, s.redisClient, driverID)
	if err != nil || pos == nil {
		return err
	}

	return redis.AddAvailableDriver(ctx, s.redisClient, driverID, pos.Latitude, pos.Longitude)
}

// CountAvailable reports how many drivers can be matched right now (for metrics).
func (s *DriverService) CountAvailable(ctx context.Context) (int64, error) {
	return redis.CountAvailableDrivers(ctx, s.redisClient)
}
