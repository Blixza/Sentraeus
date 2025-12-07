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
	// ID is the unique identifier for this history record.
	ID uuid.UUID

	// ServiceID is the foreign key linking this record to the Service that was checked.
	ServiceID uuid.UUID

	// Status is the final result of the check (e.g., StatusUp, StatusDown).
	Status Status

	// ResponseTime is the total duration (in milliseconds) of the HTTP request.
	ResponseTime int

	// HTTPStatus is the raw HTTP status code received during the check (e.g., 200, 404).
	HTTPStatus int

	// CheckedAt is the timestamp when the service check was completed.
	CheckedAt time.Time
}
