package service

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/utils"
)

const dispatchBatchSize = 50

// DispatcherConfig controls how unassigned rides are retried.
type DispatcherConfig struct {
	Interval   time.Duration // how often to scan for unassigned rides
	RetryAfter time.Duration // minimum ride age before a retry
	Timeout    time.Duration // ride age after which it is cancelled
}

// RetryPendingAssignments re-requests a driver for rides that are still
// waiting, and cancels rides that waited longer than the timeout.
func (s *RideService) RetryPendingAssignments(
	ctx context.Context,
	cfg DispatcherConfig,
) error {
	now := s.now()

	rides, err := s.repo.FindAwaitingDriver(now.Add(-cfg.RetryAfter), dispatchBatchSize)
	if err != nil {
		return err
	}

	for i := range rides {
		ride := &rides[i]

		if now.Sub(ride.CreatedAt) >= cfg.Timeout {
			if _, err := s.cancel(ctx, ride, model.CancelReasonNoDrivers); err != nil {
				utils.L().Warn("failed to expire ride", zap.Uint("ride_id", ride.ID), zap.Error(err))
			}
			continue
		}

		if err := s.requestDriver(ctx, ride); err != nil {
			utils.L().Warn("retry matching failed", zap.Uint("ride_id", ride.ID), zap.Error(err))
		}
	}

	return nil
}

// RunDispatcher calls RetryPendingAssignments on a ticker until ctx is done.
func (s *RideService) RunDispatcher(ctx context.Context, cfg DispatcherConfig) {
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.RetryPendingAssignments(ctx, cfg); err != nil {
				utils.L().Error("dispatcher run failed", zap.Error(err))
			}
		}
	}
}
