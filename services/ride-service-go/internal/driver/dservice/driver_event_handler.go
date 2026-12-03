package dservice

import (
	"context"
	"errors"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
)

func (s *DriverService) HandleRideRequested(
	ctx context.Context,
	e event.Event,
) error {
	rideRequested, ok := e.(event.RideRequested)
	if !ok {
		return errors.New("invalid event type")
	}

	return s.AssignDriverToRide(ctx, rideRequested)
}

// HandleRideCompleted frees the driver once the trip is over.
func (s *DriverService) HandleRideCompleted(
	ctx context.Context,
	e event.Event,
) error {
	completed, ok := e.(event.RideCompleted)
	if !ok {
		return errors.New("invalid event type")
	}

	return s.MarkAvailable(ctx, completed.DriverID)
}

// HandleRideCancelled frees the driver if one had been assigned.
func (s *DriverService) HandleRideCancelled(
	ctx context.Context,
	e event.Event,
) error {
	cancelled, ok := e.(event.RideCancelled)
	if !ok {
		return errors.New("invalid event type")
	}

	if cancelled.DriverID == nil {
		return nil
	}

	return s.MarkAvailable(ctx, *cancelled.DriverID)
}
