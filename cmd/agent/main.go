package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/monitoring-mvp/vm-agent/internal/bootstrap"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app, err := bootstrap.BuildApplication()
	if err != nil {
		log.Fatalf("failed to build application: %v", err)
	}

	if err := app.Run(ctx); err != nil {
		log.Fatalf("application stopped with error: %v", err)
	}
}
