// Package statushistory provides domain models for service status history.
package statushistory

import (
	"time"

	"github.com/google/uuid"
)

// Status represents a service status.
type Status string

const (
	// StatusUp represents a service status of UP.
	StatusUp Status = "UP"
	// StatusDown represents a service status of DOWN.
	StatusDown Status = "DOWN"
	// StatusTimeout represents a service status of TIMEOUT.
	StatusTimeout Status = "TIMEOUT"
	// StatusError represents a service status of ERROR.
	StatusError Status = "ERROR"
)

// ServiceStatusHistory represents a service status history entry.
type ServiceStatusHistory struct {
	ID           uuid.UUID
	ServiceID    uuid.UUID
	Status       Status
	ResponseTime int
	HTTPStatus   int
	CheckedAt    time.Time
}
