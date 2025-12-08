package model

import (
	"time"

	"github.com/google/uuid"
)

// Project represents a project.
type Project struct {
	ID        uuid.UUID
	Name      string
	CreatedAt time.Time
}
