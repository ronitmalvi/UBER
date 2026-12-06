package service

import (
	"context"
	"fmt"
	"strings"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

// loadForDriver fetches a ride and checks it belongs to the given driver.
func (s *RideService) loadForDriver(rideID, driverID uint) (*model.Ride, error) {
	ride, err := s.repo.GetByID(rideID)
	if err != nil {
		return nil, err
	}

	if ride.DriverID == nil || *ride.DriverID != driverID {
		return nil, fmt.Errorf(
			"%w: ride %d is not assigned to driver %d",
			apperrors.ErrForbidden,
			rideID,
			driverID,
		)
	}

	return ride, nil
}

func (s *RideService) driverTransition(
	ctx context.Context,
	rideID uint,
	driverID uint,
	next model.RideStatus,
) (*model.Ride, error) {
	ride, err := s.loadForDriver(rideID, driverID)
	if err != nil {
		return nil, err
	}

	if err := ride.TransitionTo(next, s.now()); err != nil {
		return nil, err
	}

	if err := s.repo.Update(ride); err != nil {
		return nil, err
	}

	s.publishStatus(ctx, ride)
	return ride, nil
}

// MarkDriverArrived: driver has reached the pickup point.
func (s *RideService) MarkDriverArrived(
	ctx context.Context,
	rideID uint,
	driverID uint,
) (*model.Ride, error) {
	return s.driverTransition(ctx, rideID, driverID, model.RideDriverArrived)
}

// StartRide: rider is in the car and the trip begins.
func (s *RideService) StartRide(
	ctx context.Context,
	rideID uint,
	driverID uint,
) (*model.Ride, error) {
	return s.driverTransition(ctx, rideID, driverID, model.RideStarted)
}

// CompleteRide ends the trip, fixes the final fare and frees the driver.
func (s *RideService) CompleteRide(
	ctx context.Context,
	rideID uint,
	driverID uint,
) (*model.Ride, error) {
	ride, err := s.loadForDriver(rideID, driverID)
	if err != nil {
		return nil, err
	}

	if err := ride.TransitionTo(model.RideCompleted, s.now()); err != nil {
		return nil, err
	}

	// No GPS trail is recorded yet, so the final fare is the estimate.
	// Replace this with distance travelled + waiting time once tracking exists.
	finalFare := ride.EstimatedFare
	ride.FinalFare = &finalFare

	if err := s.repo.Update(ride); err != nil {
		return nil, err
	}

	if err := s.eventBus.Publish(ctx, event.RideCompleted{
		RideID:   ride.ID,
		RiderID:  ride.RiderID,
		DriverID: driverID,
		Fare:     finalFare,
	}); err != nil {
		return nil, err
	}

	s.publishStatus(ctx, ride)
	return ride, nil
}

// CancelRequest identifies who is cancelling. Exactly one of RiderID or
// DriverID must be set.
type CancelRequest struct {
	RiderID  uint
	DriverID uint
	Reason   string
}

// CancelRide cancels a ride that has not started yet and frees the driver.
func (s *RideService) CancelRide(
	ctx context.Context,
	rideID uint,
	req CancelRequest,
) (*model.Ride, error) {
	if (req.RiderID == 0) == (req.DriverID == 0) {
		return nil, fmt.Errorf(
			"%w: provide exactly one of rider_id or driver_id",
			apperrors.ErrValidation,
		)
	}

	ride, err := s.repo.GetByID(rideID)
	if err != nil {
		return nil, err
	}

	switch {
	case req.RiderID != 0 && ride.RiderID != req.RiderID:
		return nil, fmt.Errorf("%w: ride belongs to another rider", apperrors.ErrForbidden)
	case req.DriverID != 0 && (ride.DriverID == nil || *ride.DriverID != req.DriverID):
		return nil, fmt.Errorf("%w: ride is not assigned to this driver", apperrors.ErrForbidden)
	}

	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		if req.RiderID != 0 {
			reason = "cancelled by rider"
		} else {
			reason = "cancelled by driver"
		}
	}

	return s.cancel(ctx, ride, reason)
}

func (s *RideService) cancel(
	ctx context.Context,
	ride *model.Ride,
	reason string,
) (*model.Ride, error) {
	if err := ride.TransitionTo(model.RideCancelled, s.now()); err != nil {
		return nil, err
	}

	ride.CancelReason = reason

	if err := s.repo.Update(ride); err != nil {
		return nil, err
	}

	if err := s.eventBus.Publish(ctx, event.RideCancelled{
		RideID:   ride.ID,
		RiderID:  ride.RiderID,
		DriverID: ride.DriverID,
		Reason:   reason,
	}); err != nil {
		return nil, err
	}

	s.publishStatus(ctx, ride)
	return ride, nil
}
