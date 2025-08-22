package application

import (
	"context"
	"secure-file-sharing/backend/internal/domain"
)

// healthService provides health check functionality
type HealthService struct {
	db domain.DB
}

// NewHealthService creates a new instance of HealthService
func NewHealthService(db domain.DB) *HealthService {
	return &HealthService{db: db}
}

// Check performs a health check on the database
func (h *HealthService) Check(ctx context.Context) domain.HealthStatus {
	status := "healthy"
	details := make(map[string]string)

	if err := h.db.Ping(ctx); err != nil {
		status = "unhealthy"
		details["database"] = err.Error()
	} else {
		details["database"] = "healthy"
	}

	return domain.HealthStatus{
		Status:  status,
		Details: details,
	}
}
