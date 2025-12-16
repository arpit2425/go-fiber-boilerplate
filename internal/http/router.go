package http

import (
	"server/internal/http/routes"
	"server/internal/repo"
	"server/internal/service"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupRoutes(app *fiber.App, db *mongo.Database) {
	api := app.Group("/api")
	userRepo := repo.NewUserRepo(db)

	// initialize services once
	healthService := service.NewHealthService()
	userService := service.NewUserService(userRepo)

	// register domain routes
	routes.RegisterHealthRoutes(api, healthService)
	routes.RegisterUserRoutes(api, userService)
}
