package http

import (
	"encoding/json"
	"net/http"
	"secure-file-sharing/backend/internal/interfaces/health"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func SetupRouter(logger *zap.Logger, healthChecker *health.HealthChecker) *chi.Mux {
	r := chi.NewRouter()

	// Define routes
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		resp := healthChecker.Check(r.Context())

		w.Header().Set("Content-Type", "application/json")

		if resp["status"] == "healthy" {
			w.WriteHeader(http.StatusOK)
		} else {
			logger.Error("health check failed", zap.Any("details", resp["details"]))
			w.WriteHeader(http.StatusServiceUnavailable)
		}

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			logger.Error("failed to encode health check response", zap.Error(err))
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
			return
		}
	})

	return r
}
