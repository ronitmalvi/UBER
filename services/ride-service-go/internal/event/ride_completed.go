package event

// RideCompleted is published when a driver finishes a trip.
// Payment and notification services will subscribe to this later.
type RideCompleted struct {
	RideID   uint
	RiderID  uint
	DriverID uint
	Fare     float64
}

func (RideCompleted) Name() string {
	return EventRideCompleted
}
