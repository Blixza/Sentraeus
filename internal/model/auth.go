package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	id             uuid.UUID
	email          string
	hashedPassword string
	createdAt      time.Time
}

type Session struct {
	id          uuid.UUID
	hashedToken string
	userId      uuid.UUID
	createdAt   time.Time
}
