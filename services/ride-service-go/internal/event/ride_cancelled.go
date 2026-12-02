package event

// RideCancelled is published when a rider or driver cancels a ride.
// DriverID is nil when no driver had been assigned yet.
type RideCancelled struct {
	RideID   uint
	RiderID  uint
	DriverID *uint
	Reason   string
}

func (RideCancelled) Name() string {
	return EventRideCancelled
}
