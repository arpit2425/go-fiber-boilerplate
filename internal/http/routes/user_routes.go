package routes

import (
	"github.com/gofiber/fiber/v2"
	"server/internal/http/handlers"
	"server/internal/service"
)

func RegisterUserRoutes(
	router fiber.Router,
	userService *service.UserService,
) {
	handler := handlers.NewUserHandler(userService)

	router.Get("/users/:id", handler.GetUser)
}
