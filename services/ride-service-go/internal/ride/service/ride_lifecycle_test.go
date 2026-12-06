package service

import (
	"context"
	"errors"
	"testing"
	"time"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/handler/dto"
)

const testDriverID uint = 42

// newAssignedRide creates a ride through the service with a fake driver
// matcher that always assigns testDriverID, mirroring the real event flow.
func newAssignedRide(t *testing.T) (*RideService, *fakeRideRepository, *event.InMemoryBus, *model.Ride) {
	t.Helper()

	repo := newFakeRideRepository()
	bus := event.NewInMemoryBus()
	svc := NewRideService(repo, bus)

	bus.Subscribe(event.EventRideRequested, func(ctx context.Context, e event.Event) error {
		req := e.(event.RideRequested)
		return bus.Publish(ctx, event.DriverAssigned{RideID: req.RideID, DriverID: testDriverID})
	})
	bus.Subscribe(event.EventDriverAssigned, svc.HandleDriverAssigned)

	ride, err := svc.CreateRide(context.Background(), &dto.CreateRideRequest{
		RiderID:              10,
		PickupLatitude:       28.6315,
		PickupLongitude:      77.2167,
		DestinationLatitude:  28.5355,
		DestinationLongitude: 77.3910,
	})
	if err != nil {
		t.Fatalf("create ride: %v", err)
	}

	if ride.Status != model.RideDriverAssigned || ride.DriverID == nil {
		t.Fatalf("expected ride to be assigned on creation, got %s", ride.Status)
	}

	return svc, repo, bus, ride
}

func TestFullRideLifecycleReleasesDriver(t *testing.T) {
	svc, _, bus, ride := newAssignedRide(t)
	ctx := context.Background()

	var completed *event.RideCompleted
	bus.Subscribe(event.EventRideCompleted, func(ctx context.Context, e event.Event) error {
		c := e.(event.RideCompleted)
		completed = &c
		return nil
	})

	if _, err := svc.MarkDriverArrived(ctx, ride.ID, testDriverID); err != nil {
		t.Fatalf("arrive: %v", err)
	}
	if _, err := svc.StartRide(ctx, ride.ID, testDriverID); err != nil {
		t.Fatalf("start: %v", err)
	}

	done, err := svc.CompleteRide(ctx, ride.ID, testDriverID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}

	if done.Status != model.RideCompleted {
		t.Errorf("expected COMPLETED, got %s", done.Status)
	}
	if done.FinalFare == nil || *done.FinalFare != done.EstimatedFare {
		t.Errorf("expected final fare to be set")
	}
	if completed == nil || completed.DriverID != testDriverID {
		t.Fatal("expected ride.completed event with the driver ID")
	}
}

func TestCreateRideComputesDistanceBasedFare(t *testing.T) {
	_, _, _, ride := newAssignedRide(t)

	if ride.DistanceKm < 18 || ride.DistanceKm > 21 {
		t.Errorf("unexpected distance %.2f", ride.DistanceKm)
	}
	if ride.EstimatedFare <= 250 {
		t.Errorf("a ~19 km trip should cost more than the old flat 250, got %v", ride.EstimatedFare)
	}
}

func TestOtherDriverCannotStartRide(t *testing.T) {
	svc, _, _, ride := newAssignedRide(t)

	_, err := svc.MarkDriverArrived(context.Background(), ride.ID, 999)
	if !errors.Is(err, apperrors.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestCannotCompleteBeforeStart(t *testing.T) {
	svc, _, _, ride := newAssignedRide(t)

	_, err := svc.CompleteRide(context.Background(), ride.ID, testDriverID)
	if !errors.Is(err, apperrors.ErrInvalidStateTransition) {
		t.Fatalf("expected invalid transition, got %v", err)
	}
}

func TestRiderCancelPublishesEventWithDriver(t *testing.T) {
	svc, _, bus, ride := newAssignedRide(t)

	var cancelled *event.RideCancelled
	bus.Subscribe(event.EventRideCancelled, func(ctx context.Context, e event.Event) error {
		c := e.(event.RideCancelled)
		cancelled = &c
		return nil
	})

	got, err := svc.CancelRide(context.Background(), ride.ID, CancelRequest{RiderID: 10})
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}

	if got.Status != model.RideCancelled || got.CancelReason == "" {
		t.Errorf("expected cancelled ride with a reason")
	}
	if cancelled == nil || cancelled.DriverID == nil || *cancelled.DriverID != testDriverID {
		t.Fatal("expected ride.cancelled event carrying the driver to release")
	}
}

func TestCancelRejectsWrongRiderAndStartedRides(t *testing.T) {
	svc, _, _, ride := newAssignedRide(t)
	ctx := context.Background()

	if _, err := svc.CancelRide(ctx, ride.ID, CancelRequest{RiderID: 11}); !errors.Is(err, apperrors.ErrForbidden) {
		t.Fatalf("expected forbidden for another rider, got %v", err)
	}

	if _, err := svc.CancelRide(ctx, ride.ID, CancelRequest{}); !errors.Is(err, apperrors.ErrValidation) {
		t.Fatalf("expected validation error without an actor, got %v", err)
	}

	_, _ = svc.MarkDriverArrived(ctx, ride.ID, testDriverID)
	_, _ = svc.StartRide(ctx, ride.ID, testDriverID)

	if _, err := svc.CancelRide(ctx, ride.ID, CancelRequest{RiderID: 10}); !errors.Is(err, apperrors.ErrInvalidStateTransition) {
		t.Fatalf("expected started ride to be non-cancellable, got %v", err)
	}
}

func TestCreateRideSucceedsWhenNoDriverMatched(t *testing.T) {
	repo := newFakeRideRepository()
	bus := event.NewInMemoryBus()
	svc := NewRideService(repo, bus)

	// Matching fails: booking must still succeed and stay REQUESTED.
	bus.Subscribe(event.EventRideRequested, func(ctx context.Context, e event.Event) error {
		return errors.New("redis down")
	})

	ride, err := svc.CreateRide(context.Background(), &dto.CreateRideRequest{
		RiderID:              10,
		PickupLatitude:       28.6315,
		PickupLongitude:      77.2167,
		DestinationLatitude:  28.5355,
		DestinationLongitude: 77.3910,
	})
	if err != nil {
		t.Fatalf("expected booking to succeed, got %v", err)
	}
	if ride.Status != model.RideRequested {
		t.Errorf("expected REQUESTED, got %s", ride.Status)
	}
}

func TestDispatcherRetriesAndExpiresRides(t *testing.T) {
	repo := newFakeRideRepository()
	bus := event.NewInMemoryBus()
	svc := NewRideService(repo, bus)

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	fresh := &model.Ride{RiderID: 1, Status: model.RideRequested}
	fresh.CreatedAt = now.Add(-30 * time.Second)
	stale := &model.Ride{RiderID: 2, Status: model.RideRequested}
	stale.CreatedAt = now.Add(-10 * time.Minute)
	_ = repo.Create(fresh)
	_ = repo.Create(stale)

	retried := map[uint]bool{}
	bus.Subscribe(event.EventRideRequested, func(ctx context.Context, e event.Event) error {
		retried[e.(event.RideRequested).RideID] = true
		return nil
	})

	err := svc.RetryPendingAssignments(context.Background(), DispatcherConfig{
		RetryAfter: 10 * time.Second,
		Timeout:    5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("dispatcher: %v", err)
	}

	if !retried[fresh.ID] {
		t.Error("expected fresh ride to be retried")
	}
	if retried[stale.ID] {
		t.Error("stale ride should not be retried")
	}

	expired, _ := repo.GetByID(stale.ID)
	if expired.Status != model.RideCancelled {
		t.Errorf("expected stale ride to be cancelled, got %s", expired.Status)
	}
}

func TestRiderCannotBookTwoRidesAtOnce(t *testing.T) {
	svc, _, _, ride := newAssignedRide(t)
	ctx := context.Background()

	req := &dto.CreateRideRequest{
		RiderID:              ride.RiderID,
		PickupLatitude:       28.6315,
		PickupLongitude:      77.2167,
		DestinationLatitude:  28.5355,
		DestinationLongitude: 77.3910,
	}

	if _, err := svc.CreateRide(ctx, req); !errors.Is(err, apperrors.ErrConflict) {
		t.Fatalf("expected conflict while a ride is active, got %v", err)
	}

	if _, err := svc.CancelRide(ctx, ride.ID, CancelRequest{RiderID: ride.RiderID}); err != nil {
		t.Fatalf("cancel: %v", err)
	}

	if _, err := svc.CreateRide(ctx, req); err != nil {
		t.Fatalf("expected booking after cancel to work, got %v", err)
	}
}

func TestGetRideForActorOnlyShowsOwnRides(t *testing.T) {
	svc, _, _, ride := newAssignedRide(t)

	if _, err := svc.GetRideForActor(ride.ID, Actor{RiderID: ride.RiderID}); err != nil {
		t.Errorf("rider should see own ride: %v", err)
	}
	if _, err := svc.GetRideForActor(ride.ID, Actor{DriverID: testDriverID}); err != nil {
		t.Errorf("assigned driver should see the ride: %v", err)
	}
	if _, err := svc.GetRideForActor(ride.ID, Actor{RiderID: ride.RiderID + 1}); !errors.Is(err, apperrors.ErrNotFound) {
		t.Errorf("other rider must not see the ride, got %v", err)
	}
	if _, err := svc.GetRideForActor(ride.ID, Actor{DriverID: testDriverID + 1}); !errors.Is(err, apperrors.ErrNotFound) {
		t.Errorf("other driver must not see the ride, got %v", err)
	}
}

func TestEveryStateChangeIsPublished(t *testing.T) {
	repo := newFakeRideRepository()
	bus := event.NewInMemoryBus()
	svc := NewRideService(repo, bus)

	var statuses []string
	bus.Subscribe(event.EventRideStatusChanged, func(ctx context.Context, e event.Event) error {
		statuses = append(statuses, e.(event.RideStatusChanged).Status)
		return nil
	})
	bus.Subscribe(event.EventRideRequested, func(ctx context.Context, e event.Event) error {
		return bus.Publish(ctx, event.DriverAssigned{RideID: e.(event.RideRequested).RideID, DriverID: testDriverID})
	})
	bus.Subscribe(event.EventDriverAssigned, svc.HandleDriverAssigned)

	ctx := context.Background()
	ride, err := svc.CreateRide(ctx, &dto.CreateRideRequest{
		RiderID: 10, PickupLatitude: 28.6, PickupLongitude: 77.2,
		DestinationLatitude: 28.5, DestinationLongitude: 77.3,
	})
	if err != nil {
		t.Fatal(err)
	}

	if active, _ := svc.ActiveRideForDriver(testDriverID); active == nil || active.ID != ride.ID {
		t.Fatal("expected the ride to be the driver's active ride")
	}

	_, _ = svc.MarkDriverArrived(ctx, ride.ID, testDriverID)
	_, _ = svc.StartRide(ctx, ride.ID, testDriverID)
	_, _ = svc.CompleteRide(ctx, ride.ID, testDriverID)

	want := []string{"DRIVER_ASSIGNED", "DRIVER_ARRIVED", "STARTED", "COMPLETED"}
	if len(statuses) != len(want) {
		t.Fatalf("expected %v, got %v", want, statuses)
	}
	for i := range want {
		if statuses[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, statuses)
		}
	}

	if active, _ := svc.ActiveRideForRider(10); active != nil {
		t.Fatal("completed ride must not be active")
	}
}
