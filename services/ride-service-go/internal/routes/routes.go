package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/auth"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/config"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/dhandler"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/handler"
	rideHandler "github.com/ronitmalvi/UBER/ride-service-go/internal/ride/handler"
)

// RegisterRoutes wires the HTTP API. Everything except /health needs a
// valid access token from the user-auth service.
func RegisterRoutes(
	router *gin.Engine,
	cfg *config.Config,
	verifier *auth.Verifier,
	driverLookup auth.DriverLookup,
	rides *rideHandler.RideHandler,
	drivers *dhandler.DriverHandler,
	live http.Handler,
	metrics http.Handler,
) {
	router.GET("/health", handler.Health(cfg))

	// Prometheus scrape endpoint (optionally protected by METRICS_TOKEN).
	router.GET("/metrics", gin.WrapH(metrics))

	// WebSocket for live updates; it checks the token itself because
	// browsers pass it as ?token= rather than a header.
	router.GET("/ws", gin.WrapH(live))

	api := router.Group("", auth.Authenticate(verifier))

	riderOnly := auth.RequireRole(auth.RoleRider)
	driverOnly := auth.RequireRole(auth.RoleDriver)
	actor := auth.ResolveActor(driverLookup)

	rideRoutes := api.Group("/rides")
	{
		rideRoutes.POST("", riderOnly, rides.CreateRide)
		rideRoutes.GET("", actor, rides.ListRides)
		rideRoutes.GET("/:id", actor, rides.GetRideByID)
		rideRoutes.POST("/:id/cancel", actor, rides.CancelRide)
		rideRoutes.POST("/:id/arrive", driverOnly, actor, rides.DriverArrived)
		rideRoutes.POST("/:id/start", driverOnly, actor, rides.StartRide)
		rideRoutes.POST("/:id/complete", driverOnly, actor, rides.CompleteRide)
	}

	driverRoutes := api.Group("/drivers")
	{
		driverRoutes.POST("", driverOnly, drivers.CreateDriver)
		driverRoutes.POST("/nearby", drivers.FindNearbyDrivers)
		driverRoutes.GET("/me", driverOnly, actor, drivers.GetMe)
		driverRoutes.POST("/me/online", driverOnly, actor, drivers.GoOnline)
		driverRoutes.POST("/me/offline", driverOnly, actor, drivers.GoOffline)
		driverRoutes.PUT("/me/location", driverOnly, actor, drivers.UpdateLocation)
		driverRoutes.GET("/:id", drivers.GetDriver)
	}
}
