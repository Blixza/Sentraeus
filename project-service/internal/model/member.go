// Package model contains the data models for the project service.
package model

import "github.com/google/uuid"

// Member represents a member of a project.
type Member struct {
	ID        uuid.UUID
	ProjectID uuid.UUID
	UserID    uuid.UUID
	Role      string
}
