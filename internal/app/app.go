package app

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"server/internal/http"
)

type App struct {
	server *fiber.App
}

func New() *App {
	app := fiber.New(fiber.Config{
		Prefork:      false,
		AppName:     "myapp",
		IdleTimeout: 5,
	})

	http.SetupRoutes(app)

	return &App{server: app}
}

func (a *App) Start() error {
	log.Println("server started on :8080")
	return a.server.Listen(":8080")
}

func (a *App) Stop() {
	log.Println("server stopped")
	_ = a.server.Shutdown()
}
