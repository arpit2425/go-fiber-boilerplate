package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"server/internal/app"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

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
