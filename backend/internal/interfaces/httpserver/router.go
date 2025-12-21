package httpserver

import (
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/interfaces/httpserver/handlers"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"

	"github.com/go-chi/chi/v5"
)

func SetupRouter(logger domain.Logger, tokenService domain.TokenService, healthHandler *handlers.HealthHandler, authHandler *handlers.AuthHandler, fileHandler *handlers.FileHandler) *chi.Mux {
	r := chi.NewRouter()

	// Health
	r.Get("/health", healthHandler.Check)

	// Auth
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	r.Route("/files", func(r chi.Router) {
		r.Use(middleware.RequireAuth(logger, tokenService))
		r.Post("/", fileHandler.UploadFile)
	})

	return r
}
