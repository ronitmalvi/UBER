// Package app wires config, storage, services, events and HTTP together.
package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/auth"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/config"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/database"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/dhandler"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/drepository"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/driver/dservice"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/metrics"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/realtime"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/redis"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/handler"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/repository"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/ride/service"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/routes"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/utils"
)

type Application struct {
	cfg         *config.Config
	db          *gorm.DB
	redisClient *goredis.Client
	rideService *service.RideService
	server      *http.Server

	stopDispatcher context.CancelFunc
}

func New(cfg *config.Config) (*Application, error) {
	verifier, err := auth.NewVerifier(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAudience)
	if err != nil {
		return nil, err
	}

	db, err := database.Connect(cfg)
	if err != nil {
		return nil, fmt.Errorf("connect PostgreSQL: %w", err)
	}

	// AutoMigrate keeps the schema in sync with the models.
	if err := db.AutoMigrate(&model.Ride{}, &model.Driver{}); err != nil {
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	redisClient, err := redis.Connect(cfg)
	if err != nil {
		return nil, fmt.Errorf("connect Redis: %w", err)
	}

	bus := event.NewInMemoryBus()

	driverRepo := drepository.NewDriverRepository(db)
	driverService := dservice.NewDriverService(driverRepo, redisClient, bus) // updates both DB and Redis
	driverService.SetMatchRadiusKm(cfg.MatchRadiusKm)

	rideRepo := repository.NewRideRepository(db)
	rideService := service.NewRideService(rideRepo, bus)

	bus.Subscribe(event.EventRideRequested, driverService.HandleRideRequested)
	bus.Subscribe(event.EventDriverAssigned, rideService.HandleDriverAssigned)
	bus.Subscribe(event.EventRideCompleted, driverService.HandleRideCompleted)
	bus.Subscribe(event.EventRideCancelled, driverService.HandleRideCancelled)

	// Live updates over WebSocket.
	hub := realtime.NewHub()
	realtime.NewNotifier(hub, rideService).Register(bus)

	// Prometheus metrics: HTTP traffic, ride outcomes, live gauges.
	appMetrics := metrics.New(metrics.Gauges{
		AvailableDrivers: driverService.CountAvailable,
		LiveConnections:  hub.Connections,
	})
	appMetrics.Register(bus)

	router := gin.New()
	router.Use(
		// /ws carries the token in the query string; keep it out of the logs.
		gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/ws", "/metrics"}}),
		gin.Recovery(),
		appMetrics.Middleware(),
	)
	routes.RegisterRoutes(
		router,
		cfg,
		verifier,
		driverService,
		handler.NewRideHandler(rideService),
		dhandler.NewDriverHandler(driverService),
		realtime.NewHandler(hub, verifier, driverService, rideService),
		appMetrics.Handler(cfg.MetricsToken),
	)

	return &Application{
		cfg:         cfg,
		db:          db,
		redisClient: redisClient,
		rideService: rideService,
		server: &http.Server{
			Addr:              ":" + cfg.ServerPort,
			Handler:           router,
			ReadHeaderTimeout: 10 * time.Second,
		},
	}, nil
}

// Start runs the HTTP server and the dispatcher in the background.
// Errors from the server are sent on the returned channel.
func (a *Application) Start() <-chan error {
	errs := make(chan error, 1)

	ctx, cancel := context.WithCancel(context.Background())
	a.stopDispatcher = cancel

	go a.rideService.RunDispatcher(ctx, service.DispatcherConfig{
		Interval:   a.cfg.DispatchInterval,
		RetryAfter: a.cfg.AssignmentRetry,
		Timeout:    a.cfg.AssignmentTimeout,
	})

	go func() {
		utils.L().Info("Server started",
			zap.String("application", a.cfg.AppName),
			zap.String("port", a.cfg.ServerPort),
		)

		if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errs <- err
		}
	}()

	return errs
}

// Shutdown stops accepting requests, waits for in-flight ones, then closes
// connections.
func (a *Application) Shutdown(ctx context.Context) error {
	if a.stopDispatcher != nil {
		a.stopDispatcher()
	}

	err := a.server.Shutdown(ctx)

	if closeErr := a.redisClient.Close(); closeErr != nil {
		utils.L().Warn("closing Redis", zap.Error(closeErr))
	}

	if sqlDB, dbErr := a.db.DB(); dbErr == nil {
		_ = sqlDB.Close()
	}

	return err
}
