package broker

import (
	"context"
	"fmt"
	"monitoring_service/internal/logger"
	"net"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

const (
	eventTopic = "events_topic"
)

//go:generate mockgen -source=producer.go -destination=../../../test/mocks/broker/broker.go -package=mock_broker
type Producer interface {
	Produce(ctx context.Context, key, payload []byte) error
	Close() error
}

type KafkaProducer struct {
	writer *kafka.Writer
	log    *zap.Logger
}

func NewProducer(ctx context.Context, host string, port string) *KafkaProducer {
	log := logger.FromContext(ctx)

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:      []string{net.JoinHostPort(host, port)},
		Topic:        eventTopic,
		BatchTimeout: 10 * time.Millisecond,
		BatchSize:    10,
		RequiredAcks: int(kafka.RequireAll),
	})

	log.Info("kafka producer initialized")

	return &KafkaProducer{
		writer: writer,
		log:    log,
	}
}

func (p *KafkaProducer) Close() error {
	p.log.Info("kafka producer closing...")

	return p.writer.Close()
}

func (p *KafkaProducer) Produce(ctx context.Context, key, payload []byte) error {
	msg := kafka.Message{
		Key:   key,
		Value: payload,
		Time:  time.Now(),
	}

	err := p.writer.WriteMessages(ctx, msg)
	if err != nil {
		p.log.Error("message writing error", zap.Error(err))

		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}
