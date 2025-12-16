package routes

import (
	"github.com/gofiber/fiber/v2"
	"server/internal/http/handlers"
	"server/internal/service"
)

func RegisterHealthRoutes(
	router fiber.Router,
	healthService *service.HealthService,
) {
	handler := handlers.NewHealthHandler(healthService)

	router.Get("/health", handler.Health)
}
