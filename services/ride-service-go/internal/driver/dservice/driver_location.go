package dservice

import (
	"context"
	"fmt"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/redis"
)

// UpdateLocation stores the driver's position. Only drivers that are online
// and free are placed in the matching index, so a driver on a trip who keeps
// sending pings is never matched to a second ride.
func (s *DriverService) UpdateLocation(
	ctx context.Context,
	driverID uint,
	latitude float64,
	longitude float64,
) error {

	if err := ValidateCoordinates(latitude, longitude); err != nil {
		return err
	}

	driver, err := s.repo.GetByID(driverID)
	if err != nil {
		return err
	}

	if !driver.IsOnline {
		return fmt.Errorf("%w: go online before sending location", apperrors.ErrDriverOffline)
	}

	if err := redis.SetDriverLocation(ctx, s.redisClient, driverID, latitude, longitude); err != nil {
		return err
	}

	if driver.IsAvailable {
		return redis.AddAvailableDriver(ctx, s.redisClient, driverID, latitude, longitude)
	}

	return nil
}

func ValidateCoordinates(
	latitude float64,
	longitude float64,
) error {

	if latitude < -90 || latitude > 90 {
		return fmt.Errorf("%w: latitude must be between -90 and 90", apperrors.ErrValidation)
	}

	if longitude < -180 || longitude > 180 {
		return fmt.Errorf("%w: longitude must be between -180 and 180", apperrors.ErrValidation)
	}

	return nil
}
