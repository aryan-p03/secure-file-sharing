package main

import (
	"context"
	"net/http"
	"secure-file-sharing/backend/config"
	"secure-file-sharing/backend/health"
	"secure-file-sharing/backend/postgres"
	"secure-file-sharing/backend/routes"

	"go.uber.org/zap"
)

func main() {
	// Create a context for the application
	ctx := context.Background()

	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}
	defer func() {
		if err := logger.Sync(); err != nil {
			logger.Error("failed to sync logger", zap.Error(err))
		}
	}()

	// Load configuration
	cfg, err := config.Get()
	if err != nil {
		logger.Fatal("failed to load configuration", zap.Error(err))
	}
	logger.Info("loaded configuration", zap.Any("config", cfg))

	// Initialize database connection
	db, err := postgres.GetDB(ctx, cfg)
	if err != nil {
		logger.Fatal("failed to initialize database connection", zap.Error(err))
	}
	defer db.Close()
	logger.Info("database connection established")

	// Initialize health checker
	healthChecks := map[string]health.HealthCheckFunc{
		"database": health.DBHealthCheck(db),
	}
	healthChecker := health.NewHealthChecker(healthChecks)

	// Initialize HTTP server
	r := routes.SetupRouter(logger, healthChecker)
	if err := http.ListenAndServe(cfg.ServerPort, r); err != nil {
		logger.Fatal("failed to start server", zap.Error(err))
	}
}
