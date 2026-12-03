package service

import "context"

// DriverMatcher is the slice of the driver service that ride logic may need.
// Kept as an interface so the ride service does not depend on the driver
// package directly (Dependency Inversion).
type DriverMatcher interface {
	Reserve(ctx context.Context, driverID uint) (bool, error)
	MarkAvailable(ctx context.Context, driverID uint) error
}
