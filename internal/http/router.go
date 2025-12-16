package http

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	// "myapp/internal/http/handlers"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/health", func(ctx *fiber.Ctx) error {
		fmt.Println("Health api")
		return nil
	})
}
