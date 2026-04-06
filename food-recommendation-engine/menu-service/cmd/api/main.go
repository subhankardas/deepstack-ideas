package main

import (
	"log/slog"

	"github.com/subhankardas/deepstack-ideas/foodflix/internal/server"
)

func main() {
	app := server.New()

	slog.Info("Starting server on port 8080")
	if err := app.Listen(":8080"); err != nil {
		slog.Error("Failed to start server", slog.String("error", err.Error()))
	}
}
