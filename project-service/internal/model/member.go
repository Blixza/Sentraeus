// Package model contains the data models for the project service.
package model

import "github.com/google/uuid"

// Member represents a member of a project.
type Member struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"projectId"`
	UserID    uuid.UUID `json:"userId"`
	Role      string    `json:"role"`
}
