package event

import "time"

// RideStatusChanged is published after every ride state change
// (assigned, arrived, started, completed, cancelled). The realtime
// notifier pushes it to the rider and driver over WebSocket.
type RideStatusChanged struct {
	RideID   uint
	RiderID  uint
	DriverID *uint
	Status   string

	PickupLatitude       float64
	PickupLongitude      float64
	DestinationLatitude  float64
	DestinationLongitude float64
	EstimatedFare        float64
	FinalFare            *float64
	CancelReason         string

	RequestedAt time.Time // when the ride was booked
	At          time.Time // when this change happened
}

func (RideStatusChanged) Name() string {
	return EventRideStatusChanged
}
