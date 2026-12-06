package realtime

import (
	"time"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

const (
	TypeConnected      = "connected"
	TypeRideStatus     = "ride.status"
	TypeDriverLocation = "driver.location"
)

// RidePayload is the ride as sent to clients.
type RidePayload struct {
	RideID               uint      `json:"ride_id"`
	Status               string    `json:"status"`
	RiderID              uint      `json:"rider_id"`
	DriverID             *uint     `json:"driver_id"`
	PickupLatitude       float64   `json:"pickup_latitude"`
	PickupLongitude      float64   `json:"pickup_longitude"`
	DestinationLatitude  float64   `json:"destination_latitude"`
	DestinationLongitude float64   `json:"destination_longitude"`
	EstimatedFare        float64   `json:"estimated_fare"`
	FinalFare            *float64  `json:"final_fare"`
	CancelReason         string    `json:"cancel_reason,omitempty"`
	At                   time.Time `json:"at"`
}

type DriverLocationPayload struct {
	RideID    uint      `json:"ride_id"`
	DriverID  uint      `json:"driver_id"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	At        time.Time `json:"at"`
}

type ConnectedPayload struct {
	Role       string       `json:"role"`
	ID         uint         `json:"id"`
	ActiveRide *RidePayload `json:"active_ride"`
}

func payloadFromEvent(e event.RideStatusChanged) RidePayload {
	return RidePayload{
		RideID:               e.RideID,
		Status:               e.Status,
		RiderID:              e.RiderID,
		DriverID:             e.DriverID,
		PickupLatitude:       e.PickupLatitude,
		PickupLongitude:      e.PickupLongitude,
		DestinationLatitude:  e.DestinationLatitude,
		DestinationLongitude: e.DestinationLongitude,
		EstimatedFare:        e.EstimatedFare,
		FinalFare:            e.FinalFare,
		CancelReason:         e.CancelReason,
		At:                   e.At,
	}
}

func payloadFromRide(r *model.Ride) *RidePayload {
	if r == nil {
		return nil
	}
	return &RidePayload{
		RideID:               r.ID,
		Status:               string(r.Status),
		RiderID:              r.RiderID,
		DriverID:             r.DriverID,
		PickupLatitude:       r.PickupLatitude,
		PickupLongitude:      r.PickupLongitude,
		DestinationLatitude:  r.DestinationLatitude,
		DestinationLongitude: r.DestinationLongitude,
		EstimatedFare:        r.EstimatedFare,
		FinalFare:            r.FinalFare,
		CancelReason:         r.CancelReason,
		At:                   r.UpdatedAt,
	}
}
