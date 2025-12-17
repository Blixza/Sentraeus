// Package domain contains domain models.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user.
type User struct {
	ChatID    int64
	Token     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Project represents a project.
type Project struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

// Service represents a service.
type Service struct {
	ID        uuid.UUID
	ChatID    int64
	Name      string
	URL       string
	CreatedAt time.Time
}

// KafkaMessage represents a Kafka message.
type KafkaMessage struct {
	ServiceURL string    `json:"service_url"`
	Message    string    `json:"message"`
	Timestamp  time.Time `json:"timestamp"`
	Metadata   Metadata  `json:"metadata"`
}

// Metadata represents metadata associated with a Kafka message.
type Metadata struct {
	Source string            `json:"source,omitempty"`
	Tags   []string          `json:"tags,omitempty"`
	Extra  map[string]string `json:"extra,omitempty"`
}
