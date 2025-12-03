// Package model contains the data models for the authentication service.
package model

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system.
type User struct {
	ID             uuid.UUID
	Email          string
	HashedPassword string
	CreatedAt      time.Time
}

// Session represents a user session in the system.
type Session struct {
	ID          uuid.UUID `json:"id"`
	HashedToken string    `json:"hashedToken"`
	UserID      uuid.UUID `json:"userId"`
	CreatedAt   time.Time `json:"createdAt"`
}
