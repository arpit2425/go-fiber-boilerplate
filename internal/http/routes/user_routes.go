package routes

import (
	"server/internal/http/handlers"
	"server/internal/service"

	"github.com/gofiber/fiber/v2"
)

func RegisterUserRoutes(
	router fiber.Router,
	userService *service.UserService,
) {
	handler := handlers.NewUserHandler(userService)
	router.Get("/users", handler.GetUsers)
	router.Post("/users", handler.CreateUser)

	router.Get("/users/:id", handler.GetUser)
}
