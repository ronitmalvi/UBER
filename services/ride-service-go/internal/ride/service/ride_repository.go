package service

import (
	"time"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

// Actor is the caller as seen by ride logic. Exactly one field is set.
type Actor struct {
	RiderID  uint
	DriverID uint
}

// RideFilter narrows a ride listing. Zero values mean "any".
type RideFilter struct {
	RiderID  uint
	DriverID uint
	Status   model.RideStatus
	Limit    int
}

type RideRepository interface {
	Create(ride *model.Ride) error
	Update(ride *model.Ride) error
	GetByID(id uint) (*model.Ride, error)
	List(filter RideFilter) ([]model.Ride, error)

	// HasActiveRide reports whether the rider has a ride that is not yet
	// completed or cancelled.
	HasActiveRide(riderID uint) (bool, error)

	// FindActive returns the newest not-finished ride of the actor's rider
	// or driver, or nil when there is none.
	FindActive(actor Actor) (*model.Ride, error)

	// FindAwaitingDriver returns REQUESTED rides with no driver that were
	// created before the given time, oldest first.
	FindAwaitingDriver(createdBefore time.Time, limit int) ([]model.Ride, error)
}
