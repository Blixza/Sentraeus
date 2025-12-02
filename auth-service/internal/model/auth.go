package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID             uuid.UUID
	Email          string
	HashedPassword string
	CreatedAt      time.Time
}

type Session struct {
	ID          uuid.UUID
	HashedToken string
	UserID      uuid.UUID
	CreatedAt   time.Time
}
