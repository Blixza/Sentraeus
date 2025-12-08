package monitoringservice

import (
	"context"
	"log"
	"monitoring_service/internal/config"
	"monitoring_service/internal/db"
	"monitoring_service/internal/db/postgres"
	"monitoring_service/internal/kafka/broker"
	"monitoring_service/internal/logger"
	usecase "monitoring_service/internal/service_checker"
	"time"

	"go.uber.org/zap"
)

/**
* TODO бот.
 */
type TelegramNotifier struct{}

func (t *TelegramNotifier) Notify(serviceName string, status string) error {
	log.Printf("Telegram notify: %s is %s", serviceName, status)

	return nil
}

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

	producer := broker.NewProducer(ctx)
	defer producer.Close()

	serviceRepo := postgres.NewServiceRepo(db)
	historyRepo := postgres.NewStatusHistoryPool(db)
	notifier := &TelegramNotifier{}
	
	checker := usecase.New(serviceRepo, historyRepo, producer, log, notifier)
	
	ticker := time.NewTicker(time.Duration(cfg.CheckIntervalsSecs) * time.Second)
	defer ticker.Stop()
	
	consumer := broker.NewConsumer(ctx, "notification-service-group")
	defer consumer.Close()

	go consumer.Start(ctx, broker.HandleStatusEvent)

	log.Info("service checker started")
	
	checker.CheckAll(ctx)

	for {
        select {
        case <-ctx.Done():
            log.Info("application context cancelled, shutting down")

            return
            
        case <-ticker.C:
            checker.CheckAll(ctx)
        }
    }
}