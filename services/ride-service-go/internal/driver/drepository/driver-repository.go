package drepository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

type DriverRepository struct {
	db *gorm.DB
}

func NewDriverRepository(
	db *gorm.DB,
) *DriverRepository {
	return &DriverRepository{
		db: db,
	}
}

func (r *DriverRepository) Create(
	driver *model.Driver,
) error {
	return r.db.Create(driver).Error
}

func (r *DriverRepository) GetByID(
	id uint,
) (*model.Driver, error) {
	var driver model.Driver
	if err := r.db.First(&driver, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("driver %d: %w", id, apperrors.ErrNotFound)
		}
		return nil, err
	}
	return &driver, nil
}

func (r *DriverRepository) Update(
	driver *model.Driver,
) error {
	return r.db.Save(driver).Error
}

func (r *DriverRepository) GetByUserID(
	userID uint,
) (*model.Driver, error) {
	var driver model.Driver
	if err := r.db.Where("user_id = ?", userID).First(&driver).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("driver profile for user %d: %w", userID, apperrors.ErrNotFound)
		}
		return nil, err
	}
	return &driver, nil
}

// TryReserve atomically flips an online, available driver to busy.
// It returns false when the driver was already taken or went offline, so two
// concurrent ride requests can never get the same driver.
func (r *DriverRepository) TryReserve(id uint) (bool, error) {
	result := r.db.Model(&model.Driver{}).
		Where("id = ? AND is_online = ? AND is_available = ?", id, true, true).
		Update("is_available", false)

	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

// Release marks a driver available again, but only if still online.
func (r *DriverRepository) Release(id uint) (bool, error) {
	result := r.db.Model(&model.Driver{}).
		Where("id = ? AND is_online = ?", id, true).
		Update("is_available", true)

	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}
