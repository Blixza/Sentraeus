// Package app provides the application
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

// Application represents the application
type Application struct {
	config    *config.Config
	bot       *bot.Bot
	kafka     *kafka.Consumer
	redisRepo *repository_redis.RedisRepository
	wg        sync.WaitGroup
}

// New returns a new Application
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

// Start starts the application
func (a *Application) Start(ctx context.Context) error {
	log := logger.FromContext(ctx)

	log.Info("Starting application...")

	a.wg.Add(1)

	go func() {
		defer a.wg.Done()

		err := a.kafka.Start(ctx)
		if err != nil {
			log.Error("Kafka consumer stopped with error", zap.Error(err))
		}
	}()

	a.wg.Add(1)

	go func() {
		defer a.wg.Done()

		err := a.bot.Start(ctx)
		if err != nil {
			log.Error("Telegram bot stopped with error", zap.Error(err))
		}
	}()

	log.Info("Application started successfully")

	return nil
}

// Stop stops the application
func (a *Application) Stop(ctx context.Context) error {
	log := logger.FromContext(ctx)

	log.Info("Stopping application...")

	err := a.kafka.Stop()
	if err != nil {
		log.Error("Error stopping Kafka consumer:", zap.Error(err))
	}

	err = a.bot.Stop(ctx)
	if err != nil {
		log.Error("Error stopping Telegram bot:", zap.Error(err))
	}

	err = a.redisRepo.Close()
	if err != nil {
		log.Error("Error closing Redis repository:", zap.Error(err))
	}

	a.wg.Wait()

	log.Info("Application stopped")

	return nil
}
