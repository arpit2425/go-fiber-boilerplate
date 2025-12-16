package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"server/internal/app"
	"syscall"
	"github.com/joho/godotenv"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system env")
	}

	application := app.New()

	go func() {
		if err := application.Start(); err != nil {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	application.Stop()
}
