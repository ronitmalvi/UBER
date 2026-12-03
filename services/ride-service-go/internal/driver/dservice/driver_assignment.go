package dservice

import (
	"context"
	"errors"

	"go.uber.org/zap"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/utils"
)

// AssignDriverToRide tries the nearest drivers in order and reserves the
// first one that is still free. If nobody is free the ride stays REQUESTED
// and the dispatcher retries later.
func (s *DriverService) AssignDriverToRide(
	ctx context.Context,
	rideRequested event.RideRequested,
) error {

	candidates, err := s.FindCandidateDrivers(
		ctx,
		rideRequested.PickupLatitude,
		rideRequested.PickupLongitude,
		s.matchRadiusKm,
	)
	if err != nil {
		if errors.Is(err, apperrors.ErrNoDriversAvailable) {
			utils.L().Info("no drivers available yet", zap.Uint("ride_id", rideRequested.RideID))
			return nil
		}
		return err
	}

	for _, candidate := range candidates {
		reserved, err := s.Reserve(ctx, candidate.DriverID)
		if err != nil {
			return err
		}
		if !reserved {
			continue // taken by another ride or went offline
		}

		assigned := event.DriverAssigned{
			RideID:   rideRequested.RideID,
			DriverID: candidate.DriverID,
		}

		if err := s.eventBus.Publish(ctx, assigned); err != nil {
			// The ride could not take this driver (e.g. it was cancelled
			// meanwhile). Free the driver so they are not stuck as busy.
			if releaseErr := s.MarkAvailable(ctx, candidate.DriverID); releaseErr != nil {
				utils.L().Error("failed to release driver",
					zap.Uint("driver_id", candidate.DriverID),
					zap.Error(releaseErr),
				)
			}
			return err
		}

		utils.L().Info("driver assigned",
			zap.Uint("ride_id", rideRequested.RideID),
			zap.Uint("driver_id", candidate.DriverID),
			zap.Float64("distance_km", candidate.Distance),
		)
		return nil
	}

	utils.L().Info("all nearby drivers were taken", zap.Uint("ride_id", rideRequested.RideID))
	return nil
}
