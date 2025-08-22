package httpserver

import (
	"secure-file-sharing/backend/internal/interfaces/httpserver/handlers"

	"github.com/go-chi/chi/v5"
)

func SetupRouter(healthHandler *handlers.HealthHandler) *chi.Mux {
	r := chi.NewRouter()

	// Define routes
	r.Get("/health", healthHandler.Check)

	return r
}
