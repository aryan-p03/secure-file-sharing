package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/infrastructure/config"
	"secure-file-sharing/backend/internal/infrastructure/filestorage"
	"secure-file-sharing/backend/internal/infrastructure/logger"
	"secure-file-sharing/backend/internal/infrastructure/postgres"
	"secure-file-sharing/backend/internal/infrastructure/security"
	"secure-file-sharing/backend/internal/infrastructure/token"
	"secure-file-sharing/backend/internal/interfaces/httpserver"
	"secure-file-sharing/backend/internal/interfaces/httpserver/handlers"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

const (
	maxRetries    = 10
	retryInterval = 2 * time.Second
)

func main() {
	// Create a context for the application
	ctx := context.Background()

	// Load configuration
	cfg, err := config.Get()
	if err != nil {
		log.Fatal("failed to load configuration", err)
	}

	// Initialize logger
	logger, err := logger.NewZapLogger(cfg.IsProduction)
	if err != nil {
		log.Fatal("failed to initialize logger", err)
	}
	defer func() {
		err = logger.Sync()
		if err != nil {
			log.Fatal("failed to sync logger", err)
		}
	}()

	// Initialize database connection
	connString := "postgres://" + cfg.DatabaseConfig.User + ":" + cfg.DatabaseConfig.Password + "@" +
		cfg.DatabaseConfig.Host + ":" + cfg.DatabaseConfig.Port + "/" + cfg.DatabaseConfig.DBName

	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		logger.Fatal("failed to initialize database connection", zap.Error(err))
	}
	defer pool.Close()
	db := postgres.New(pool)

	// Initialize repositories
	userRepository := postgres.NewUserRepository(db)
	fileRepository := postgres.NewFileRepository(db)
	folderRepository := postgres.NewFolderRepository(db)
	shareRepository := postgres.NewShareRepository(db)
	auditLogRepository := postgres.NewAuditLogRepository(db)

	// Initialize Minio client
	minioClient, err := filestorage.New(cfg.MinioConfig.Endpoint, cfg.MinioConfig.AccessKeyID, cfg.MinioConfig.SecretAccessKey, cfg.MinioConfig.UseSSL)
	if err != nil {
		logger.Fatal("failed to initialize Minio client", zap.Error(err))
	}

	// Wait for MinIO to be ready
	for i := 0; i < maxRetries; i++ {
		err = minioClient.HealthCheck(ctx)
		if err == nil {
			break
		}
		logger.Warn("MinIO not ready yet, retrying...", zap.Int("attempt", i+1), zap.Error(err))
		time.Sleep(retryInterval)
	}
	if err != nil {
		logger.Fatal("failed to connect to MinIO after max retries", zap.Error(err))
	}

	// Ensure all buckets exist
	for _, bucketName := range cfg.MinioConfig.Buckets {
		err = minioClient.EnsureBucketExists(ctx, bucketName)
		if err != nil {
			logger.Fatal("failed to ensure bucket exists", zap.String("bucket", bucketName), zap.Error(err))
		}
	}

	// Initialize hasher
	argon2idParams := security.Argon2idParams{
		Time:    cfg.Argon2idConfig.Time,
		Memory:  cfg.Argon2idConfig.Memory,
		Threads: cfg.Argon2idConfig.Threads,
		KeyLen:  cfg.Argon2idConfig.KeyLen,
		SaltLen: cfg.Argon2idConfig.SaltLen,
	}

	hasher, err := security.NewArgon2idHasher(argon2idParams)
	if err != nil {
		logger.Fatal("failed to initialize hasher", zap.Error(err))
	}

	// Initialize services and handlers
	healthService := application.NewHealthService(db, minioClient)
	healthHandler := handlers.NewHealthHandler(healthService, logger)

	tokenGenerator := token.NewTokenGenerator(cfg.JWTConfig.SecretKey, cfg.JWTConfig.AccessTokenDuration, cfg.JWTConfig.RefreshTokenDuration)
	tokenService := application.NewTokenService(tokenGenerator)

	userService := application.NewUserService(userRepository, hasher)
	userHandler := handlers.NewUserHandler(userService, logger)
	authHandler := handlers.NewAuthHandler(userService, tokenService, logger)

	fileService := application.NewFileService(fileRepository, folderRepository, userRepository, shareRepository, auditLogRepository, minioClient, cfg.MinioConfig.Buckets["files"])
	fileHandler := handlers.NewFileHandler(fileService, logger)

	folderService := application.NewFolderService(folderRepository, shareRepository, auditLogRepository)
	folderHandler := handlers.NewFolderHandler(folderService, logger)

	// Initialize HTTP server
	r := httpserver.SetupRouter(logger, tokenGenerator, healthHandler, userHandler, authHandler, fileHandler, folderHandler)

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
	ctxShutdown, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctxShutdown); err != nil {
		logger.Error("server forced to shutdown", zap.Error(err))
	}

	logger.Info("server exited properly")
}
