package httpserver

import (
	"secure-file-sharing/backend/internal/interfaces/httpserver/handlers"

	"github.com/go-chi/chi/v5"
)

func SetupRouter(healthHandler *handlers.HealthHandler, authHandler *handlers.AuthHandler) *chi.Mux {
	r := chi.NewRouter()

	// Health
	r.Get("/health", healthHandler.Check)

	// Auth
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	return r
}
