package kafka

import (
	"context"
)

// MessageHandler is a Kafka message handler.
type MessageHandler interface {
	NotifyUser(ctx context.Context, chatID int64, serviceURL, message string)
	GetUserServices(chatID int64) []string
	FindUsersByService(ctx context.Context, serviceURL string) ([]int64, error)
}

// Config is a Kafka configuration.
type Config struct {
	Brokers []string
	Topic   string
	GroupID string
}
