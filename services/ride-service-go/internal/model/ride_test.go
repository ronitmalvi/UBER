package model

import (
	"errors"
	"testing"
	"time"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
)

func TestHappyPathTransitions(t *testing.T) {
	ride := &Ride{Status: RideRequested}
	now := time.Now()

	steps := []RideStatus{
		RideDriverAssigned,
		RideDriverArrived,
		RideStarted,
		RideCompleted,
	}

	for _, next := range steps {
		if err := ride.TransitionTo(next, now); err != nil {
			t.Fatalf("transition to %s failed: %v", next, err)
		}
	}

	if ride.CompletedAt == nil || ride.StartedAt == nil || ride.AssignedAt == nil {
		t.Fatal("expected lifecycle timestamps to be set")
	}

	if ride.IsActive() {
		t.Fatal("completed ride should not be active")
	}
}

func TestInvalidTransitionsAreRejected(t *testing.T) {
	cases := []struct {
		from RideStatus
		to   RideStatus
	}{
		{RideRequested, RideStarted},
		{RideRequested, RideCompleted},
		{RideDriverAssigned, RideCompleted},
		{RideStarted, RideCancelled},
		{RideCompleted, RideCancelled},
		{RideCancelled, RideDriverAssigned},
	}

	for _, tc := range cases {
		ride := &Ride{Status: tc.from}
		err := ride.TransitionTo(tc.to, time.Now())
		if !errors.Is(err, apperrors.ErrInvalidStateTransition) {
			t.Errorf("%s -> %s: expected invalid transition, got %v", tc.from, tc.to, err)
		}
		if ride.Status != tc.from {
			t.Errorf("status must not change on a rejected transition")
		}
	}
}
