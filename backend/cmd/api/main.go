package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mariolazzari/cr2-sinapsi/internal/config"
	"github.com/mariolazzari/cr2-sinapsi/internal/logger"
)

func main() {
	// Main app context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Read enviroment
	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	// Logger
	appLogger := logger.New(cfg.App.Env)
	appLogger.Debug("Logger initialized")

	// Database

	// wait for temination
	<-ctx.Done()
}
