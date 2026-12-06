package realtime

import (
	"context"

	"go.uber.org/zap"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/utils"
)

// RideLookup finds the ride a rider or driver is currently on.
type RideLookup interface {
	ActiveRideForRider(riderID uint) (*model.Ride, error)
	ActiveRideForDriver(driverID uint) (*model.Ride, error)
}

// Notifier turns domain events into WebSocket messages.
// Its handlers never return errors: a failed push must not fail a booking.
type Notifier struct {
	hub   *Hub
	rides RideLookup
}

func NewNotifier(hub *Hub, rides RideLookup) *Notifier {
	return &Notifier{hub: hub, rides: rides}
}

func (n *Notifier) Register(bus event.Bus) {
	bus.Subscribe(event.EventRideStatusChanged, n.onRideStatus)
	bus.Subscribe(event.EventDriverLocationUpdated, n.onDriverLocation)
}

func (n *Notifier) onRideStatus(ctx context.Context, e event.Event) error {
	changed, ok := e.(event.RideStatusChanged)
	if !ok {
		return nil
	}

	msg := Message{Type: TypeRideStatus, Data: payloadFromEvent(changed)}

	n.hub.SendTo(RiderAudience(changed.RiderID), msg)
	if changed.DriverID != nil {
		n.hub.SendTo(DriverAudience(*changed.DriverID), msg)
	}
	return nil
}

func (n *Notifier) onDriverLocation(ctx context.Context, e event.Event) error {
	loc, ok := e.(event.DriverLocationUpdated)
	if !ok || !loc.OnTrip {
		return nil
	}

	ride, err := n.rides.ActiveRideForDriver(loc.DriverID)
	if err != nil {
		utils.L().Warn("live location: ride lookup failed", zap.Uint("driver_id", loc.DriverID), zap.Error(err))
		return nil
	}
	if ride == nil {
		return nil
	}

	n.hub.SendTo(RiderAudience(ride.RiderID), Message{
		Type: TypeDriverLocation,
		Data: DriverLocationPayload{
			RideID:    ride.ID,
			DriverID:  loc.DriverID,
			Latitude:  loc.Latitude,
			Longitude: loc.Longitude,
			At:        loc.At,
		},
	})
	return nil
}
