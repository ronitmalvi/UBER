package model

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
)

type RideStatus string

const (
	RideRequested       RideStatus = "REQUESTED"
	RideSearchingDriver RideStatus = "SEARCHING_DRIVER"
	RideDriverAssigned  RideStatus = "DRIVER_ASSIGNED"
	RideDriverArrived   RideStatus = "DRIVER_ARRIVED"
	RideStarted         RideStatus = "STARTED"
	RideCompleted       RideStatus = "COMPLETED"
	RideCancelled       RideStatus = "CANCELLED"
)

// CancelReasonNoDrivers is set by the dispatcher on rides that timed out
// waiting for a driver (metrics count these separately).
const CancelReasonNoDrivers = "no drivers available"

// allowedTransitions is the ride state machine. Anything not listed is rejected.
var allowedTransitions = map[RideStatus][]RideStatus{
	RideRequested:       {RideSearchingDriver, RideDriverAssigned, RideCancelled},
	RideSearchingDriver: {RideDriverAssigned, RideCancelled},
	RideDriverAssigned:  {RideDriverArrived, RideCancelled},
	RideDriverArrived:   {RideStarted, RideCancelled},
	RideStarted:         {RideCompleted},
}

type Ride struct {
	gorm.Model

	RiderID uint `gorm:"index"`

	DriverID *uint `gorm:"index"` // Pointer to allow null value when no driver is assigned

	PickupLatitude  float64
	PickupLongitude float64

	DestinationLatitude  float64
	DestinationLongitude float64

	DistanceKm float64

	EstimatedFare float64

	FinalFare *float64 // Pointer to allow null value when final fare is not yet calculated

	Status RideStatus `gorm:"type:varchar(32);index"`

	AssignedAt   *time.Time
	ArrivedAt    *time.Time
	StartedAt    *time.Time
	CompletedAt  *time.Time
	CancelledAt  *time.Time
	CancelReason string
}

// CanTransitionTo reports whether the ride may move to the next status.
func (r *Ride) CanTransitionTo(next RideStatus) bool {
	for _, allowed := range allowedTransitions[r.Status] {
		if allowed == next {
			return true
		}
	}
	return false
}

// TransitionTo moves the ride to the next status and stamps the matching time.
func (r *Ride) TransitionTo(next RideStatus, at time.Time) error {
	if !r.CanTransitionTo(next) {
		return fmt.Errorf(
			"%w: %s -> %s",
			apperrors.ErrInvalidStateTransition,
			r.Status,
			next,
		)
	}

	r.Status = next

	switch next {
	case RideDriverAssigned:
		r.AssignedAt = &at
	case RideDriverArrived:
		r.ArrivedAt = &at
	case RideStarted:
		r.StartedAt = &at
	case RideCompleted:
		r.CompletedAt = &at
	case RideCancelled:
		r.CancelledAt = &at
	}

	return nil
}

// IsActive is true while the ride is still in progress.
func (r *Ride) IsActive() bool {
	return r.Status != RideCompleted && r.Status != RideCancelled
}
