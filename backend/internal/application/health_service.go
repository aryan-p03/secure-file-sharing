package application

import (
	"context"
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/domain/models"
)

//go:generate mockgen -source=health_service.go -destination=../mocks/application/health_service_mock.go -package=applicationmocks

// HealthService defines the interface for health check operations
type HealthService interface {
	Check(ctx context.Context) models.HealthStatus
}

// healthService provides health check functionality
type healthService struct {
	db          domain.DB
	fileStorage domain.FileStorage
}

// NewHealthService creates a new instance of healthService
func NewHealthService(db domain.DB, fileStorage domain.FileStorage) *healthService {
	return &healthService{db: db, fileStorage: fileStorage}
}

// Check performs a health check on the database
func (h *healthService) Check(ctx context.Context) models.HealthStatus {
	status := "healthy"
	details := make(map[string]string)

	// Check Database health
	if err := h.db.Ping(ctx); err != nil {
		status = "unhealthy"
		details["database"] = err.Error()
	} else {
		details["database"] = "healthy"
	}

	// Check File Storage health
	if err := h.fileStorage.HealthCheck(ctx); err != nil {
		status = "unhealthy"
		details["file_storage"] = err.Error()
	} else {
		details["file_storage"] = "healthy"
	}

	return models.HealthStatus{
		Status:  status,
		Details: details,
	}
}
