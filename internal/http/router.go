package http

import (
	"server/internal/http/handlers"

	"github.com/gofiber/fiber/v2"
	// "myapp/internal/http/handlers"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/health", handlers.Health)
}
