// Package kafka provides Kafka functionality
package kafka

import (
	"context"
	"fmt"

	"tg-bot-monitor/internal/config"
	"tg-bot-monitor/internal/logger"

	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

// Consumer is a Kafka consumer
type Consumer struct {
	consumer sarama.Consumer
	handler  MessageHandler
	config   Config
	stopChan chan struct{}
}

// NewConsumer returns a new Kafka consumer
func NewConsumer(cfg config.Config, brokers []string, topic string, handler MessageHandler) *Consumer {
	return &Consumer{
		handler: handler,
		config: Config{
			Brokers: brokers,
			Topic:   topic,
			GroupID: cfg.Environment + "-service-monitor",
		},
		stopChan: make(chan struct{}),
	}
}

// Start starts the Kafka consumer
func (c *Consumer) Start(ctx context.Context) error {
	log := logger.FromContext(ctx)

	kafkaConfig := sarama.NewConfig()
	kafkaConfig.Consumer.Return.Errors = true
	kafkaConfig.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumer, err := sarama.NewConsumer(c.config.Brokers, kafkaConfig)
	if err != nil {
		return fmt.Errorf("failed to create Kafka consumer: %w", err)
	}

	c.consumer = consumer

	partitionConsumer, err := consumer.ConsumePartition(c.config.Topic, 0, sarama.OffsetNewest)
	if err != nil {
		return fmt.Errorf("failed to consume partition: %w", err)
	}

	log.Info("Kafka consumer started",
		zap.String("topic", c.config.Topic),
		zap.String("brokers", c.config.Brokers[0]))

	go c.consumeMessages(ctx, partitionConsumer)

	return nil
}

// Stop stops the Kafka consumer
func (c *Consumer) Stop() error {
	close(c.stopChan)

	if c.consumer != nil {
		err := c.consumer.Close()
		if err != nil {
			return fmt.Errorf("failed to close Kafka consumer: %w", err)
		}
	}

	return nil
}

func (c *Consumer) consumeMessages(ctx context.Context, partitionConsumer sarama.PartitionConsumer) {
	log := logger.FromContext(ctx)

	defer partitionConsumer.Close()

	for {
		select {
		case msg := <-partitionConsumer.Messages():
			c.processMessage(msg.Value)
		case err := <-partitionConsumer.Errors():
			log.Error("Kafka consumer error", zap.Error(err))
		case <-ctx.Done():
			log.Info("Kafka consumer stopped by context")

			return
		case <-c.stopChan:
			log.Info("Kafka consumer stopped")

			return
		}
	}
}
