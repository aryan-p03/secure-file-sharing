package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/infrastructure/config"
	"secure-file-sharing/backend/internal/infrastructure/logger"
	"secure-file-sharing/backend/internal/infrastructure/postgres"
	"secure-file-sharing/backend/internal/interfaces/httpserver"
	"secure-file-sharing/backend/internal/interfaces/httpserver/handlers"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	// Create a context for the application
	ctx := context.Background()

	// Initialize logger
	logger, err := logger.NewZapLogger()
	if err != nil {
		log.Fatal("failed to initialize logger", err)
	}
	defer func() {
		err = logger.Sync()
		if err != nil {
			log.Fatal("failed to sync logger", err)
		}
	}()

	// Load configuration
	cfg, err := config.Get()
	if err != nil {
		logger.Fatal("failed to load configuration", zap.Error(err))
	}

	// Initialize database connection
	connString := "postgres://" + cfg.PostgresUser + ":" + cfg.PostgresPassword + "@" +
		cfg.PostgresHost + ":" + cfg.PostgresPort + "/" + cfg.PostgresDB

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		logger.Fatal("failed to initialize database connection", zap.Error(err))
	}
	defer pool.Close()
	db := postgres.New(pool)

	// Initialize services and handlers
	healthService := application.NewHealthService(db)
	healthHandler := handlers.NewHealthHandler(healthService, logger)

	// Initialize HTTP server
	r := httpserver.SetupRouter(healthHandler)

	// Create the HTTP server
	server := &http.Server{
		Addr:    cfg.ServerPort,
		Handler: r,
	}

	// Listen for termination signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		logger.Info("server is starting", zap.String("port", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server failed", zap.Error(err))
		}
	}()

	<-stop

	logger.Info("shutting down gracefully...")

	// Graceful shutdown
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctxShutdown); err != nil {
		logger.Error("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server exited properly")
}
