package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/auth"
	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/handler/dto"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/service"
)

type RideHandler struct {
	service *service.RideService // A RideHandler contains a RideService.
}

func NewRideHandler( // Constructor function for RideHandler.
	service *service.RideService,
) *RideHandler {
	return &RideHandler{
		service: service,
	}
}

func respondError(c *gin.Context, err error) {
	c.JSON(apperrors.HTTPStatus(err), gin.H{
		"success": false,
		"error":   err.Error(),
	})
}

func badRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": message})
}

func parseRideID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		badRequest(c, "invalid ride id")
		return 0, false
	}
	return uint(id), true
}

func actorFrom(c *gin.Context) service.Actor {
	a := auth.ActorFrom(c)
	return service.Actor{RiderID: a.RiderID, DriverID: a.DriverID}
}

func toRideResponse(ride *model.Ride) dto.GetRideResponse {
	return dto.GetRideResponse{
		ID:                   ride.ID,
		RiderID:              ride.RiderID,
		DriverID:             ride.DriverID,
		Status:               string(ride.Status),
		PickupLatitude:       ride.PickupLatitude,
		PickupLongitude:      ride.PickupLongitude,
		DestinationLatitude:  ride.DestinationLatitude,
		DestinationLongitude: ride.DestinationLongitude,
		DistanceKm:           ride.DistanceKm,
		EstimatedFare:        ride.EstimatedFare,
		FinalFare:            ride.FinalFare,
		CancelReason:         ride.CancelReason,
		CreatedAt:            ride.CreatedAt,
		AssignedAt:           ride.AssignedAt,
		ArrivedAt:            ride.ArrivedAt,
		StartedAt:            ride.StartedAt,
		CompletedAt:          ride.CompletedAt,
		CancelledAt:          ride.CancelledAt,
	}
}

func (h *RideHandler) CreateRide(c *gin.Context) {
	var req dto.CreateRideRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err.Error())
		return
	}

	req.RiderID = auth.IdentityFrom(c).UserID

	ride, err := h.service.CreateRide(c.Request.Context(), &req)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.CreateRideResponse{
		ID:         ride.ID,
		RiderID:    ride.RiderID,
		DriverID:   ride.DriverID,
		Status:     string(ride.Status),
		DistanceKm: ride.DistanceKm,
		Fare:       ride.EstimatedFare,
	})
}

func (h *RideHandler) GetRideByID(c *gin.Context) {
	rideID, ok := parseRideID(c)
	if !ok {
		return
	}

	ride, err := h.service.GetRideForActor(rideID, actorFrom(c))
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    toRideResponse(ride),
	})
}

// ListRides: GET /rides?status=COMPLETED&limit=20
// Riders get their rides, drivers get the rides they drove.
func (h *RideHandler) ListRides(c *gin.Context) {
	actor := actorFrom(c)

	filter := service.RideFilter{
		RiderID:  actor.RiderID,
		DriverID: actor.DriverID,
		Status:   model.RideStatus(c.Query("status")),
	}

	if raw := c.Query("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 0 {
			badRequest(c, "invalid limit")
			return
		}
		filter.Limit = limit
	}

	rides, err := h.service.ListRides(filter)
	if err != nil {
		respondError(c, err)
		return
	}

	data := make([]dto.GetRideResponse, 0, len(rides))
	for i := range rides {
		data = append(data, toRideResponse(&rides[i]))
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

type driverAction func(ctx *gin.Context, rideID, driverID uint) (*model.Ride, error)

func (h *RideHandler) handleDriverAction(c *gin.Context, action driverAction) {
	rideID, ok := parseRideID(c)
	if !ok {
		return
	}

	ride, err := action(c, rideID, actorFrom(c).DriverID)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": toRideResponse(ride)})
}

// POST /rides/:id/arrive (assigned driver)
func (h *RideHandler) DriverArrived(c *gin.Context) {
	h.handleDriverAction(c, func(ctx *gin.Context, rideID, driverID uint) (*model.Ride, error) {
		return h.service.MarkDriverArrived(ctx.Request.Context(), rideID, driverID)
	})
}

// POST /rides/:id/start (assigned driver)
func (h *RideHandler) StartRide(c *gin.Context) {
	h.handleDriverAction(c, func(ctx *gin.Context, rideID, driverID uint) (*model.Ride, error) {
		return h.service.StartRide(ctx.Request.Context(), rideID, driverID)
	})
}

// POST /rides/:id/complete (assigned driver)
func (h *RideHandler) CompleteRide(c *gin.Context) {
	h.handleDriverAction(c, func(ctx *gin.Context, rideID, driverID uint) (*model.Ride, error) {
		return h.service.CompleteRide(ctx.Request.Context(), rideID, driverID)
	})
}

// POST /rides/:id/cancel  {"reason": "changed plans"} (body optional)
// The rider or the assigned driver can cancel.
func (h *RideHandler) CancelRide(c *gin.Context) {
	rideID, ok := parseRideID(c)
	if !ok {
		return
	}

	var req dto.CancelRideRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		badRequest(c, err.Error())
		return
	}

	actor := actorFrom(c)

	ride, err := h.service.CancelRide(c.Request.Context(), rideID, service.CancelRequest{
		RiderID:  actor.RiderID,
		DriverID: actor.DriverID,
		Reason:   req.Reason,
	})
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": toRideResponse(ride)})
}
