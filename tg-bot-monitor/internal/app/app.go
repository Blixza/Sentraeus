// internal/app/app.go
package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"tg-bot-monitor/internal/bot"
	"tg-bot-monitor/internal/config"
	"tg-bot-monitor/internal/kafka"
	"tg-bot-monitor/internal/logger"
	repository_redis "tg-bot-monitor/internal/repository/redis"

	"go.uber.org/zap"
)

type Application struct {
	config    *config.Config
	bot       *bot.Bot
	kafka     *kafka.Consumer
	redisRepo *repository_redis.RedisRepository
	wg        sync.WaitGroup
}

func New(cfg *config.Config) (*Application, error) {
	redisRepo, err := repository_redis.NewRedisRepository(
		context.Background(),
		cfg.RedisConfig.RedisURL,
		30*24*time.Hour,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis repository: %w", err)
	}

	tgBot, err := bot.New(context.Background(), cfg.TelegramToken, redisRepo)
	if err != nil {
		return nil, fmt.Errorf("failed to create bot: %w", err)
	}

	kafkaConsumer := kafka.NewConsumer(*cfg, cfg.KafkaConfig.Brokers, cfg.KafkaConfig.Topic, tgBot)

	return &Application{
		config:    cfg,
		bot:       tgBot,
		kafka:     kafkaConsumer,
		redisRepo: redisRepo,
	}, nil
}

func (a *Application) Start(ctx context.Context) error {
	log := logger.LoggerFromContext(ctx)

	log.Info("Starting application...")

	a.wg.Add(1)
	
	go func() {
		defer a.wg.Done()
		if err := a.kafka.Start(ctx); err != nil {
			log.Error("Kafka consumer stopped with error", zap.Error(err))
		}
	}()

	a.wg.Add(1)
	
	go func() {
		defer a.wg.Done()
		if err := a.bot.Start(ctx); err != nil {
			log.Error("Telegram bot stopped with error", zap.Error(err))
		}
	}()

	log.Info("Application started successfully")
	return nil
}

func (a *Application) Stop(ctx context.Context) error {
	log := logger.LoggerFromContext(ctx)

	log.Info("Stopping application...")

	if err := a.kafka.Stop(); err != nil {
		log.Error("Error stopping Kafka consumer:", zap.Error(err))
	}

	if err := a.bot.Stop(ctx); err != nil {
		log.Error("Error stopping Telegram bot:", zap.Error(err))
	}

	if err := a.redisRepo.Close(); err != nil {
		log.Error("Error closing Redis repository:", zap.Error(err))
	}

	a.wg.Wait()

	log.Info("Application stopped")
	return nil
}
