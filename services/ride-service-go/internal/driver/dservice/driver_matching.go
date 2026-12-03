package dservice

import (
	"context"
	"fmt"
	"strconv"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/dhandler/dto"
	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/redis"
)

func (s *DriverService) FindNearbyDrivers(
	ctx context.Context,
	latitude float64,
	longitude float64,
	radiusKm float64,
) ([]dto.NearbyDriver, error) {

	if err := ValidateCoordinates(latitude, longitude); err != nil {
		return nil, err
	}

	if radiusKm <= 0 || radiusKm > maxSearchRadiusKm {
		return nil, fmt.Errorf(
			"%w: radius_km must be between 0 and %.0f",
			apperrors.ErrValidation,
			maxSearchRadiusKm,
		)
	}

	results, err := redis.FindNearbyDrivers(
		ctx,
		s.redisClient,
		latitude,
		longitude,
		radiusKm,
		0, // no limit
	)
	if err != nil {
		return nil, err
	}

	nearbyDrivers := make([]dto.NearbyDriver, 0, len(results))

	for _, driver := range results {
		driverID, err := strconv.ParseUint(driver.Name, 10, 64)
		if err != nil {
			continue
		}

		nearbyDrivers = append(nearbyDrivers, dto.NearbyDriver{
			DriverID:  uint(driverID),
			Distance:  driver.Dist,
			Latitude:  driver.Latitude,
			Longitude: driver.Longitude,
		})
	}

	return nearbyDrivers, nil
}

// FindCandidateDrivers returns the closest available drivers, nearest first.
func (s *DriverService) FindCandidateDrivers(
	ctx context.Context,
	latitude float64,
	longitude float64,
	radiusKm float64,
) ([]dto.BestDriver, error) {

	if err := ValidateCoordinates(latitude, longitude); err != nil {
		return nil, err
	}

	results, err := redis.FindNearbyDrivers(
		ctx,
		s.redisClient,
		latitude,
		longitude,
		radiusKm,
		matchCandidates,
	)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, apperrors.ErrNoDriversAvailable
	}

	candidates := make([]dto.BestDriver, 0, len(results))
	for _, r := range results {
		driverID, err := strconv.ParseUint(r.Name, 10, 64)
		if err != nil {
			continue
		}
		candidates = append(candidates, dto.BestDriver{
			DriverID: uint(driverID),
			Distance: r.Dist,
		})
	}

	return candidates, nil
}
