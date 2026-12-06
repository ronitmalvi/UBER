// Repositories answer one question:
// How do I store or retrieve data?

package repository

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/service"
)

type RideRepository struct { // A RideRepository contains a database connection.
	db *gorm.DB
}

func NewRideRepository( // Constructor function for RideRepository.
	db *gorm.DB,
) *RideRepository {
	return &RideRepository{
		db: db,
	}
}

func (r *RideRepository) Create( // r *RideRepository -> This function belongs to RideRepository.
	ride *model.Ride,
) error {
	return r.db.Create(ride).Error
}

func (r *RideRepository) GetByID(
	id uint,
) (*model.Ride, error) {
	var ride model.Ride
	if err := r.db.First(&ride, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("ride %d: %w", id, apperrors.ErrNotFound)
		}
		return nil, err
	}
	return &ride, nil
}

func (r *RideRepository) Update(
	ride *model.Ride,
) error {
	return r.db.Save(ride).Error
}

func (r *RideRepository) List(
	filter service.RideFilter,
) ([]model.Ride, error) {
	query := r.db.Model(&model.Ride{})

	if filter.RiderID != 0 {
		query = query.Where("rider_id = ?", filter.RiderID)
	}
	if filter.DriverID != 0 {
		query = query.Where("driver_id = ?", filter.DriverID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	var rides []model.Ride
	err := query.
		Order("created_at DESC").
		Limit(filter.Limit).
		Find(&rides).Error

	return rides, err
}

func (r *RideRepository) HasActiveRide(riderID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Ride{}).
		Where("rider_id = ? AND status NOT IN ?", riderID,
			[]model.RideStatus{model.RideCompleted, model.RideCancelled}).
		Count(&count).Error

	return count > 0, err
}

func (r *RideRepository) FindActive(actor service.Actor) (*model.Ride, error) {
	query := r.db.Where("status NOT IN ?",
		[]model.RideStatus{model.RideCompleted, model.RideCancelled})

	switch {
	case actor.RiderID != 0:
		query = query.Where("rider_id = ?", actor.RiderID)
	case actor.DriverID != 0:
		query = query.Where("driver_id = ?", actor.DriverID)
	default:
		return nil, nil
	}

	var rides []model.Ride
	if err := query.Order("created_at DESC").Limit(1).Find(&rides).Error; err != nil {
		return nil, err
	}
	if len(rides) == 0 {
		return nil, nil
	}
	return &rides[0], nil
}

func (r *RideRepository) FindAwaitingDriver(
	createdBefore time.Time,
	limit int,
) ([]model.Ride, error) {
	var rides []model.Ride
	err := r.db.
		Where("status = ? AND driver_id IS NULL AND created_at < ?", model.RideRequested, createdBefore).
		Order("created_at ASC").
		Limit(limit).
		Find(&rides).Error

	return rides, err
}
