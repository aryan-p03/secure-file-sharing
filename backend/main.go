package main

import (
	"context"
	"net/http"
	"secure-file-sharing/backend/internal/application"

	"go.uber.org/zap"
)

func main() {
	// Create a context for the application
	ctx := context.Background()

	// Initialize the application
	app, err := application.NewApplication(ctx)
	if err != nil {
		panic("Failed to initialize application: " + err.Error())
	}
	defer app.DB.Close()
	defer func() {
		if err := app.Logger.Sync(); err != nil {
			app.Logger.Error("Failed to sync logger", zap.Error(err))
		}
	}()

	// Start the HTTP server
	if err := http.ListenAndServe(app.Config.ServerPort, app.Router); err != nil {
		app.Logger.Fatal("Failed to start server", zap.Error(err))
	}
}
