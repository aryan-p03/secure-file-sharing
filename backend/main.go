package main

import (
	"net/http"
	"secure-file-sharing/backend/config"
	"secure-file-sharing/backend/routes"

	"go.uber.org/zap"
)

func main() {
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

	// Setup HTTP server
	r := routes.SetupRouter()
	if err := http.ListenAndServe(cfg.ServerPort, r); err != nil {
		logger.Fatal("failed to start server", zap.Error(err))
	}
}
