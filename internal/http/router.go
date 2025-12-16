package http

import (
	"github.com/gofiber/fiber/v2"
	"server/internal/http/routes"
	"server/internal/service"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	// initialize services once
	healthService := service.NewHealthService()
	userService := service.NewUserService()

	// register domain routes
	routes.RegisterHealthRoutes(api, healthService)
	routes.RegisterUserRoutes(api, userService)
}
