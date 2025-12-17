package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ChatID    int64
	Token     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Project struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

type Service struct {
	ID        uuid.UUID
	ChatID    int64
	Name      string
	URL       string
	CreatedAt time.Time
}

type KafkaMessage struct {
	ServiceURL string    `json:"service_url"`
	Message    string    `json:"message"`
	Timestamp  time.Time `json:"timestamp"`
	Metadata   Metadata  `json:"metadata,omitempty"`
}

type Metadata struct {
	Source string            `json:"source,omitempty"`
	Tags   []string          `json:"tags,omitempty"`
	Extra  map[string]string `json:"extra,omitempty"`
}
