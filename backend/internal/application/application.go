package application

import (
	"context"
	"secure-file-sharing/backend/internal/infrastructure/config"
	"secure-file-sharing/backend/internal/infrastructure/logger"
	"secure-file-sharing/backend/internal/infrastructure/postgres"
	"secure-file-sharing/backend/internal/interfaces/health"
	"secure-file-sharing/backend/internal/interfaces/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type Application struct {
	Config        *config.Config
	DB            *pgxpool.Pool
	HealthChecker *health.HealthChecker
	Logger        *zap.Logger
	Router        *chi.Mux
}

func NewApplication(ctx context.Context) (*Application, error) {
	// Initialize logger
	logger, err := logger.NewZapLogger()
	if err != nil {
		return nil, err
	}

	// Load configuration
	cfg, err := config.Get()
	if err != nil {
		logger.Fatal("failed to load configuration", zap.Error(err))
		return nil, err
	}

	// Initialize database connection
	db, err := postgres.GetDB(ctx, cfg)
	if err != nil {
		logger.Fatal("failed to initialize database connection", zap.Error(err))
		return nil, err
	}

	// Initialize health checker
	healthChecks := map[string]health.HealthCheckFunc{
		"database": health.DBHealthCheck(db),
	}
	healthChecker := health.NewHealthChecker(healthChecks)

	// Initialize HTTP server
	r := http.SetupRouter(logger, healthChecker)

	return &Application{
		Config:        cfg,
		DB:            db,
		HealthChecker: healthChecker,
		Logger:        logger,
		Router:        r,
	}, nil
}
