// Package service defines the core domain model for a service or endpoint
// that is monitored by the application, including its configuration parameters.
package service

import "github.com/google/uuid"

// Service represents a monitored web service or endpoint.
// It contains all configuration necessary for checking the service's health status.
type Service struct {
	// ID is the unique identifier for the service.
	ID uuid.UUID

	// ProjectID is the ID of the project this service belongs to.
	ProjectID uuid.UUID

	// Name is the human-readable name of the service (e.g., "Frontend API").
	Name string

	// URL is the full endpoint URL to be checked.
	URL string

	// Method is the HTTP method to use for the check (e.g., "GET", "POST").
	Method string

	// ExpectedStatus is the HTTP status code expected for a successful check (e.g., 200).
	ExpectedStatus int

	// Interval is the minimum time (in seconds) to wait between two successive checks.
	Interval int

	// RetryCount is the maximum number of times to retry the check after a failure.
	RetryCount int

	// Timeout is the maximum time (in seconds) to wait for a single HTTP response.
	Timeout int

	// Active indicates whether the service check is currently enabled.
	Active bool
}