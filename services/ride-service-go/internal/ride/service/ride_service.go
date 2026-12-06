package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/fare"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/handler/dto"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/utils"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
	maxTripKm        = 200.0
)

type RideService struct {
	repo     RideRepository // stores the repository for ride service.
	eventBus event.Bus      // stores the event bus for ride service.
	now      func() time.Time
}

// Constructor function for RideService.
func NewRideService(
	repo RideRepository,
	bus event.Bus,
) *RideService {
	return &RideService{
		repo:     repo,
		eventBus: bus,
		now:      time.Now,
	}
}

// CreateRide stores a new ride and asks for a driver. The response reflects
// the assignment if a driver was found immediately; otherwise the ride stays
// REQUESTED and the dispatcher keeps retrying.
func (s *RideService) CreateRide(
	ctx context.Context,
	req *dto.CreateRideRequest,
) (*model.Ride, error) {

	ride := &model.Ride{
		RiderID:              req.RiderID,
		PickupLatitude:       req.PickupLatitude,
		PickupLongitude:      req.PickupLongitude,
		DestinationLatitude:  req.DestinationLatitude,
		DestinationLongitude: req.DestinationLongitude,
	}

	if err := s.ValidateRide(ride); err != nil {
		return nil, err
	}

	active, err := s.repo.HasActiveRide(ride.RiderID)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, fmt.Errorf(
			"%w: you already have a ride in progress; complete or cancel it first",
			apperrors.ErrConflict,
		)
	}

	s.initializeRide(ride)

	if err := s.calculateEstimatedFare(ride); err != nil {
		return nil, err
	}

	if err := s.repo.Create(ride); err != nil {
		return nil, err
	}

	// Matching failures must not fail the booking: the ride is saved and the
	// dispatcher will retry, so only log here.
	if err := s.requestDriver(ctx, ride); err != nil {
		utils.L().Warn("driver matching failed, will retry",
			zap.Uint("ride_id", ride.ID),
			zap.Error(err),
		)
	}

	// Event handlers update the ride through the repository, so reload it
	// to return the current status and driver.
	if fresh, err := s.repo.GetByID(ride.ID); err == nil {
		ride = fresh
	}

	return ride, nil
}

func (s *RideService) requestDriver(ctx context.Context, ride *model.Ride) error {
	return s.eventBus.Publish(ctx, event.RideRequested{
		RideID:          ride.ID,
		PickupLatitude:  ride.PickupLatitude,
		PickupLongitude: ride.PickupLongitude,
	})
}

func (s *RideService) GetRideByID(
	id uint,
) (*model.Ride, error) {
	return s.repo.GetByID(id)
}

// GetRideForActor returns the ride only to its rider or its assigned driver.
func (s *RideService) GetRideForActor(
	id uint,
	actor Actor,
) (*model.Ride, error) {
	ride, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	isRider := actor.RiderID != 0 && ride.RiderID == actor.RiderID
	isDriver := actor.DriverID != 0 && ride.DriverID != nil && *ride.DriverID == actor.DriverID

	if !isRider && !isDriver {
		// Same answer as a missing ride, so IDs cannot be probed.
		return nil, fmt.Errorf("ride %d: %w", id, apperrors.ErrNotFound)
	}

	return ride, nil
}

// ActiveRideForRider implements realtime.RideLookup.
func (s *RideService) ActiveRideForRider(riderID uint) (*model.Ride, error) {
	return s.repo.FindActive(Actor{RiderID: riderID})
}

// ActiveRideForDriver implements realtime.RideLookup.
func (s *RideService) ActiveRideForDriver(driverID uint) (*model.Ride, error) {
	return s.repo.FindActive(Actor{DriverID: driverID})
}

// publishStatus announces a state change. Live updates are best effort, so
// a failure is logged and never fails the ride operation itself.
func (s *RideService) publishStatus(ctx context.Context, ride *model.Ride) {
	err := s.eventBus.Publish(ctx, event.RideStatusChanged{
		RideID:               ride.ID,
		RiderID:              ride.RiderID,
		DriverID:             ride.DriverID,
		Status:               string(ride.Status),
		PickupLatitude:       ride.PickupLatitude,
		PickupLongitude:      ride.PickupLongitude,
		DestinationLatitude:  ride.DestinationLatitude,
		DestinationLongitude: ride.DestinationLongitude,
		EstimatedFare:        ride.EstimatedFare,
		FinalFare:            ride.FinalFare,
		CancelReason:         ride.CancelReason,
		RequestedAt:          ride.CreatedAt,
		At:                   s.now(),
	})
	if err != nil {
		utils.L().Warn("publishing ride status failed", zap.Uint("ride_id", ride.ID), zap.Error(err))
	}
}

func (s *RideService) ListRides(filter RideFilter) ([]model.Ride, error) {
	if filter.Limit <= 0 {
		filter.Limit = defaultListLimit
	}
	if filter.Limit > maxListLimit {
		filter.Limit = maxListLimit
	}
	return s.repo.List(filter)
}

func (s *RideService) ValidateRide(
	ride *model.Ride,
) error {
	if ride.RiderID == 0 {
		return fmt.Errorf("%w: rider_id is required", apperrors.ErrValidation)
	}

	if err := validateCoordinates(ride.PickupLatitude, ride.PickupLongitude); err != nil {
		return fmt.Errorf("pickup: %w", err)
	}

	if err := validateCoordinates(ride.DestinationLatitude, ride.DestinationLongitude); err != nil {
		return fmt.Errorf("destination: %w", err)
	}

	if ride.PickupLatitude == ride.DestinationLatitude &&
		ride.PickupLongitude == ride.DestinationLongitude {
		return fmt.Errorf("%w: pickup and destination cannot be same", apperrors.ErrValidation)
	}

	return nil
}

func validateCoordinates(latitude, longitude float64) error {
	if latitude < -90 || latitude > 90 {
		return fmt.Errorf("%w: latitude must be between -90 and 90", apperrors.ErrValidation)
	}
	if longitude < -180 || longitude > 180 {
		return fmt.Errorf("%w: longitude must be between -180 and 180", apperrors.ErrValidation)
	}
	return nil
}

func (s *RideService) initializeRide(
	ride *model.Ride,
) {
	ride.Status = model.RideRequested
}

func (s *RideService) calculateEstimatedFare(
	ride *model.Ride,
) error {
	distance := fare.DistanceKm(
		ride.PickupLatitude,
		ride.PickupLongitude,
		ride.DestinationLatitude,
		ride.DestinationLongitude,
	)

	if distance > maxTripKm {
		return fmt.Errorf(
			"%w: trips longer than %.0f km are not supported",
			apperrors.ErrValidation,
			maxTripKm,
		)
	}

	ride.DistanceKm = fare.Round2(distance)
	ride.EstimatedFare = fare.Estimate(distance)
	return nil
}
