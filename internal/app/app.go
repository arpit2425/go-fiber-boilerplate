package app

import (
	"context"
	"log"

	"server/internal/config"
	"server/internal/db"
	"server/internal/http"

	"github.com/gofiber/fiber/v2"
)

type App struct {
	server *fiber.App
	mongo  *db.Mongo
	port   string
}

func New() *App {
	cfg := config.Load()
	ctx := context.Background()
	mongoConn, err := db.Connect(ctx, cfg.MongoURI, cfg.Database)
	if err != nil {
		log.Fatal(err)
	}
	app := fiber.New(fiber.Config{
		Prefork:     false,
		AppName:     "myapp",
		IdleTimeout: 5,
	})

	http.SetupRoutes(app, mongoConn.DB)

	return &App{
		server: app,
		port:   cfg.Port,
	}
}

func (a *App) Start() error {
	log.Printf("server started on :%s\n", a.port)
	return a.server.Listen(":" + a.port)
}

func (a *App) Stop() {
	log.Println("server stopped")
	_ = a.server.Shutdown()
}
