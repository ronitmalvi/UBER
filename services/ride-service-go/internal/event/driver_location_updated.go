package event

import "time"

// DriverLocationUpdated is published on every location ping. OnTrip is true
// when the driver is busy with a ride, so the rider can be sent the position.
type DriverLocationUpdated struct {
	DriverID  uint
	Latitude  float64
	Longitude float64
	OnTrip    bool
	At        time.Time
}

func (DriverLocationUpdated) Name() string {
	return EventDriverLocationUpdated
}
