package statushistory

import (
	"time"

	"github.com/google/uuid"
)

// Status defines the health state of a monitored service check.
type Status string

const (
	// StatusUp indicates the service check was successful (e.g., HTTP status matched ExpectedStatus).
	StatusUp Status = "UP"

	// StatusDown indicates the service responded, but the result was unexpected (e.g., wrong HTTP status).
	StatusDown Status = "DOWN"

	// StatusTimeout indicates the service check failed due to a connection or read timeout.
	StatusTimeout Status = "TIMEOUT"

	// StatusError indicates a non-timeout related failure during the check (e.g., DNS error, request creation error).
	StatusError Status = "ERROR"
)

// ServiceStatusHistory represents a single, recorded check result for a monitored service.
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