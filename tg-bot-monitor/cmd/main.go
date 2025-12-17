// Package main is the entry point for the application.
package main

import (
	"context"
	templog "log"
	"os"
	"os/signal"
	"syscall"

	"tg-bot-monitor/internal/app"
	"tg-bot-monitor/internal/config"
	"tg-bot-monitor/internal/logger"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		templog.Fatal("Failed to load config:", err)
	}

	log := logger.Init(cfg.Environment)

	application, err := app.New(cfg)
	if err != nil {
		log.Fatal("Failed to create application:", zap.Error(err))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = application.Start(ctx)
	if err != nil {
		log.Fatal("Failed to start application:", zap.Error(err))
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Info("Shutdown signal received")

	err = application.Stop(ctx)
	if err != nil {
		log.Error("Error during shutdown:", zap.Error(err))
	}

	log.Info("Application stopped")
}
