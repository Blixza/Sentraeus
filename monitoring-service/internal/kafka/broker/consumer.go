package broker

import (
	"context"
	"encoding/json"
	"monitoring_service/internal/kafka/events"
	"monitoring_service/internal/logger"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type MessageProcessor func(ctx context.Context, msg kafka.Message) error

type KafkaConsumer struct {
	reader *kafka.Reader
	log *zap.Logger
}

func NewConsumer(ctx context.Context, groupID string) *KafkaConsumer {
	log := logger.FromContext(ctx)
	
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{brokerAddress},
		Topic:     eventTopic,
		GroupID:   groupID,
		MinBytes:  10e3,    // 10KB
		MaxBytes:  10e6,    // 10MB
		MaxWait:   1 * time.Second,
	})

	log.Info("kafka consumer initialized")

	return &KafkaConsumer{
		reader: reader,
		log: log,
	}
}

func (c *KafkaConsumer) Close() error {
	c.log.Info("kafka consumer closing")

	return c.reader.Close()
}

func (c *KafkaConsumer) Start(ctx context.Context, processor MessageProcessor) {
	c.log.Info("kafka consumer started. Waiting for messages...")

	for {
		select {
		case <-ctx.Done():
			c.log.Info("consumer loop started by context")

			return
		default:
			m, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() == nil {
					c.log.Warn("message reading error", zap.Error(err))
					time.Sleep(500 * time.Millisecond)
				}
				continue
			}

			err = processor(ctx, m)
			if err != nil {
				c.log.Warn("processor failed to handle message", zap.String("topic", m.Topic), zap.Int("offset", int(m.Offset)))
			} else {
				c.log.Info("message processed successfully", zap.Int("offset", int(m.Offset)))
			}
		}
	}
}

func HandleStatusEvent(ctx context.Context, msg kafka.Message) error {
    log := logger.FromContext(ctx)
    
    var event events.StatusEvent
    
    if err := json.Unmarshal(msg.Value, &event); err != nil {
        log.Error("failed to unmarshal status event", zap.Error(err))
        return nil
    }

    if event.NewStatus == "UP" {
        log.Info("service recovered1", zap.String("service", event.ServiceName))
    }

    return nil
}