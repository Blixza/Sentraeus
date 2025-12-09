package model

import (
	"time"

	"github.com/google/uuid"
)

// Project represents a project.
type Project struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
