package handlers

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/application"
	"secure-file-sharing/backend/internal/domain"

	"go.uber.org/zap"
)

// HealthHandler provides HTTP handlers for health checks
type HealthHandler struct {
	service *application.HealthService
	logger  domain.Logger
}

// NewHealthHandler creates a new instance of HealthHandler
func NewHealthHandler(service *application.HealthService, logger domain.Logger) *HealthHandler {
	return &HealthHandler{service: service, logger: logger}
}

// Check handles the health check request
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	healthStatus := h.service.Check(r.Context())
	w.Header().Set("Content-Type", "application/json")

	if healthStatus.Status == "healthy" {
		w.WriteHeader(http.StatusOK)
	} else {
		h.logger.Error("health check failed", zap.Any("details", healthStatus.Details))
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	if err := json.NewEncoder(w).Encode(healthStatus); err != nil {
		h.logger.Error("failed to encode response", zap.Error(err))
	}
}
