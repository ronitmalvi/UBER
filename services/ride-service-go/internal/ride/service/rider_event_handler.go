package service

import (
	"context"
	"errors"
	"fmt"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

func (s *RideService) HandleDriverAssigned(
	ctx context.Context,
	e event.Event,
) error {
	assigned, ok := e.(event.DriverAssigned)
	if !ok {
		return errors.New("invalid event type for driver assignment")
	}

	ride, err := s.GetRideByID(assigned.RideID)
	if err != nil {
		return err
	}

	// A duplicate event for the same driver is safe to ignore.
	if ride.DriverID != nil {
		if *ride.DriverID == assigned.DriverID {
			return nil
		}

		return fmt.Errorf(
			"%w: ride %d is already assigned to driver %d",
			apperrors.ErrInvalidStateTransition,
			ride.ID,
			*ride.DriverID,
		)
	}

	// Do not assign a ride that is no longer awaiting assignment
	// (e.g. the rider cancelled while matching was running).
	if err := ride.TransitionTo(model.RideDriverAssigned, s.now()); err != nil {
		return fmt.Errorf("ride %d is not awaiting driver assignment: %w", ride.ID, err)
	}

	driverID := assigned.DriverID
	ride.DriverID = &driverID

	if err := s.repo.Update(ride); err != nil {
		return err
	}

	s.publishStatus(ctx, ride)
	return nil
}
