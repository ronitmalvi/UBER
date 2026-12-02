package dhandler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/auth"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/dhandler/dto"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/dservice"
	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

type DriverHandler struct {
	service *dservice.DriverService
}

func NewDriverHandler(
	service *dservice.DriverService,
) *DriverHandler {
	return &DriverHandler{
		service: service,
	}
}

func toDriverResponse(d *model.Driver) dto.DriverResponse {
	return dto.DriverResponse{
		ID:            d.ID,
		UserID:        d.UserID,
		Name:          d.Name,
		Phone:         d.Phone,
		LicenseNumber: d.LicenseNumber,
		VehicleNumber: d.VehicleNumber,
		VehicleType:   d.VehicleType,
		IsOnline:      d.IsOnline,
		IsAvailable:   d.IsAvailable,
	}
}

func respondError(c *gin.Context, err error) {
	c.JSON(apperrors.HTTPStatus(err), gin.H{
		"success": false,
		"error":   err.Error(),
	})
}

// CreateDriver: POST /drivers (DRIVER token) — creates the caller's profile.
func (h *DriverHandler) CreateDriver(c *gin.Context) {
	var req dto.CreateDriverRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	driver, err := h.service.CreateDriver(auth.IdentityFrom(c).UserID, &req)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "driver created successfully",
		"data":    toDriverResponse(driver),
	})
}

// GetMe: GET /drivers/me — the caller's full profile.
func (h *DriverHandler) GetMe(c *gin.Context) {
	driver, err := h.service.GetDriver(auth.ActorFrom(c).DriverID)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": toDriverResponse(driver)})
}

// GetDriver: GET /drivers/:id — public profile (name and vehicle only).
func (h *DriverHandler) GetDriver(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid driver ID"})
		return
	}

	driver, err := h.service.GetDriver(uint(id))
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": dto.PublicDriverResponse{
		ID:            driver.ID,
		Name:          driver.Name,
		VehicleNumber: driver.VehicleNumber,
		VehicleType:   driver.VehicleType,
	}})
}

// UpdateLocation: PUT /drivers/me/location
func (h *DriverHandler) UpdateLocation(c *gin.Context) {
	var req dto.UpdateDriverLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	if err := h.service.UpdateLocation(
		c.Request.Context(),
		auth.ActorFrom(c).DriverID,
		req.Latitude,
		req.Longitude,
	); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "driver location updated successfully",
	})
}

// GoOnline: POST /drivers/me/online
func (h *DriverHandler) GoOnline(c *gin.Context) {
	if err := h.service.GoOnline(c.Request.Context(), auth.ActorFrom(c).DriverID); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "driver is now online"})
}

// GoOffline: POST /drivers/me/offline
func (h *DriverHandler) GoOffline(c *gin.Context) {
	if err := h.service.GoOffline(c.Request.Context(), auth.ActorFrom(c).DriverID); err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "driver is now offline"})
}

// FindNearbyDrivers: POST /drivers/nearby (any signed-in user)
func (h *DriverHandler) FindNearbyDrivers(c *gin.Context) {
	var req dto.NearbyDriversRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	drivers, err := h.service.FindNearbyDrivers(
		c.Request.Context(),
		req.Latitude,
		req.Longitude,
		req.RadiusKm,
	)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "drivers": drivers})
}
