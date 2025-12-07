// Package monitoringservice provides the main entry point for the monitoring service.
package monitoringservice

import (
	"context"
	"log"
	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/logger"
	usecase "monitoring_service/internal/service_checker"
	"time"

	"go.uber.org/zap"
)

// TelegramNotifier implements the Notifier interface for Telegram notifications.
// It sends a notification about a service status change to Telegram.
type TelegramNotifier struct{}

// Notify sends a notification about a service status change to Telegram.
func (t *TelegramNotifier) Notify(serviceName string, status string) error {
	log.Printf("Telegram notify: %s is %s", serviceName, status)

	return nil
}

// Run starts the service checker.
func Run() {
	cfg := config.Load()

	log := logger.Init(cfg.Environment)

	ctx := logger.ContextWithLogger(context.Background(), log)

	db, err := db.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to db", zap.Error(err))
	}
	defer db.Close()

	log.Info("connected to db")

	serviceRepo := postgres.NewServiceRepo(db)
	historyRepo := postgres.NewStatusHistoryPool(db)
	notifier := &TelegramNotifier{}

	checker := usecase.New(serviceRepo, historyRepo, notifier)

	ticker := time.NewTicker(time.Duration(cfg.CheckIntervalsSecs) * time.Second)
	defer ticker.Stop()

	log.Info("service checker started")

	checker.CheckAll(ctx)
}
