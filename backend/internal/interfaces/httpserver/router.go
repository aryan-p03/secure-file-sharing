package httpserver

import (
	"secure-file-sharing/backend/internal/domain"
	"secure-file-sharing/backend/internal/interfaces/httpserver/handlers"
	"secure-file-sharing/backend/internal/interfaces/httpserver/middleware"

	"github.com/go-chi/chi/v5"
)

func SetupRouter(logger domain.Logger, tokenGenerator domain.TokenGenerator, healthHandler *handlers.HealthHandler, userHandler *handlers.UserHandler, authHandler *handlers.AuthHandler, fileHandler *handlers.FileHandler, folderHandler *handlers.FolderHandler) *chi.Mux {
	r := chi.NewRouter()

	// Health
	r.Get("/health", healthHandler.Check)

	// API v1
	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {

			// Auth
			r.Route("/auth", func(r chi.Router) {
				r.Post("/register", authHandler.Register)
				r.Post("/login", authHandler.Login)
				r.Post("/refresh", authHandler.RefreshAccessToken)
				r.Post("/logout", authHandler.Logout)

				r.Group(func(r chi.Router) {
					r.Use(middleware.RequireAuth(logger, tokenGenerator))

					r.Get("/me", authHandler.Me)
				})
			})

			// Users
			r.Route("/users", func(r chi.Router) {
				r.Use(middleware.RequireAuth(logger, tokenGenerator))

				r.Get("/", userHandler.GetUsers)
				r.Get("/{userId}/public-key", userHandler.GetUserPublicKey)
			})

			// Files
			r.Route("/files", func(r chi.Router) {
				r.Use(middleware.RequireAuth(logger, tokenGenerator))

				r.Get("/", fileHandler.GetFiles)
				r.Post("/", fileHandler.UploadFile)

				r.Route("/{fileId}", func(r chi.Router) {
					r.Get("/", fileHandler.GetFile)
					r.Delete("/", fileHandler.DeleteFile)
					r.Patch("/", fileHandler.RenameFile)

					r.Get("/content", fileHandler.DownloadFile)
					r.Post("/restore", fileHandler.RestoreFile)

					r.Route("/shares", func(r chi.Router) {
						r.Get("/", fileHandler.GetFileShares)
						r.Post("/", fileHandler.ShareFile)
						r.Delete("/{recipientUserId}", fileHandler.UnshareFile)
					})
				})
			})

			// Folders
			r.Route("/folders", func(r chi.Router) {
				r.Use(middleware.RequireAuth(logger, tokenGenerator))
				r.Get("/", folderHandler.GetFolders)
				r.Post("/", folderHandler.CreateFolder)

				r.Route("/{folderId}", func(r chi.Router) {
					r.Get("/", folderHandler.GetFolder)
					r.Patch("/", folderHandler.RenameFolder)
				})
			})
		})
	})

	return r
}
