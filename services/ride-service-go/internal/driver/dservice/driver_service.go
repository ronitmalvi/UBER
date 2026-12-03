package dservice

import (
	"errors"
	"fmt"
	"strings"

	goredis "github.com/redis/go-redis/v9"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/dhandler/dto"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/drepository"
	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

const (
	defaultMatchRadiusKm = 5.0
	maxSearchRadiusKm    = 50.0
	matchCandidates      = 10
)

var allowedVehicleTypes = map[string]bool{
	"BIKE": true,
	"AUTO": true,
	"CAR":  true,
	"SUV":  true,
}

type DriverService struct {
	repo          *drepository.DriverRepository
	redisClient   *goredis.Client
	eventBus      event.Bus
	matchRadiusKm float64
}

func NewDriverService(
	repo *drepository.DriverRepository,
	redisClient *goredis.Client,
	eventBus event.Bus,
) *DriverService {
	return &DriverService{
		repo:          repo,
		redisClient:   redisClient,
		eventBus:      eventBus,
		matchRadiusKm: defaultMatchRadiusKm,
	}
}

// SetMatchRadiusKm overrides how far from the pickup point drivers are searched.
func (s *DriverService) SetMatchRadiusKm(radiusKm float64) {
	if radiusKm > 0 {
		s.matchRadiusKm = radiusKm
	}
}

// CreateDriver creates the driver profile for a DRIVER user. Each user can
// have only one profile.
func (s *DriverService) CreateDriver(
	userID uint,
	req *dto.CreateDriverRequest,
) (*model.Driver, error) {
	if _, err := s.repo.GetByUserID(userID); err == nil {
		return nil, fmt.Errorf("%w: driver profile already exists", apperrors.ErrConflict)
	} else if !errors.Is(err, apperrors.ErrNotFound) {
		return nil, err
	}

	vehicleType := strings.ToUpper(strings.TrimSpace(req.VehicleType))
	if !allowedVehicleTypes[vehicleType] {
		return nil, fmt.Errorf(
			"%w: vehicle_type must be one of BIKE, AUTO, CAR, SUV",
			apperrors.ErrValidation,
		)
	}

	driver := &model.Driver{
		UserID:        &userID,
		Name:          req.Name,
		Phone:         req.Phone,
		LicenseNumber: req.LicenseNumber,
		VehicleNumber: req.VehicleNumber,
		VehicleType:   vehicleType,
		IsOnline:      false,
		IsAvailable:   false,
	}
	if err := s.repo.Create(driver); err != nil {
		return nil, err
	}

	return driver, nil
}

func (s *DriverService) GetDriver(id uint) (*model.Driver, error) {
	return s.repo.GetByID(id)
}

// DriverIDForUser implements auth.DriverLookup.
func (s *DriverService) DriverIDForUser(userID uint) (uint, error) {
	driver, err := s.repo.GetByUserID(userID)
	if err != nil {
		return 0, err
	}
	return driver.ID, nil
}
