package main

import (
	"context"
	"log"

	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"monitoring_service/internal/db/postgres"
	usecase "monitoring_service/internal/service_checker"

	"time"
)

/**
* TODO бот
 */
type TelegramNotifier struct{}

func (t *TelegramNotifier) Notify(serviceName string, status string) error {
	log.Printf("Telegram notify: %s is %s", serviceName, status)
	return nil
}

func main() {
	ctx := context.Background()

	cfg := config.Load()

	db, err := db.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("couldn't connect to db: %v", err)
	}
	defer db.Close()

	log.Println("connected to db")

	serviceRepo := postgres.NewServiceRepo(db)
	historyRepo := postgres.NewStatusHistoryPool(db)
	notifier := &TelegramNotifier{}

	checker := usecase.New(serviceRepo, historyRepo, notifier)

	ticker := time.NewTicker(time.Duration(cfg.CheckIntervalsSecs) * time.Second)
	defer ticker.Stop()

	log.Println("service checker started")

	checker.CheckAll(ctx)
}
