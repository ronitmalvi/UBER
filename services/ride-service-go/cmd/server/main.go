package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/app"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/config"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/utils"
)

func main() {
	utils.InitLogger()
	defer utils.Logger.Sync() // flushes buffered log entries before exit

	cfg := config.Load()

	application, err := app.New(cfg)
	if err != nil {
		utils.Logger.Fatal("Failed to start application", zap.Error(err))
	}

	serverErrors := application.Start()

	// Wait for Ctrl+C / docker stop, or for the server to fail.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		utils.Logger.Info("Shutdown signal received")
	case err := <-serverErrors:
		utils.Logger.Error("Server failed", zap.Error(err))
	}

	// Give in-flight requests up to 5 seconds to finish.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := application.Shutdown(ctx); err != nil {
		utils.Logger.Error("Server forced to shutdown", zap.Error(err))
		return
	}

	utils.Logger.Info("Server exited gracefully")
}
