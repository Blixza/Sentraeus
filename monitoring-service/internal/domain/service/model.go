// Package service provides domain models for services.
package service

import "github.com/google/uuid"

// Service represents a service.
type Service struct {
	ID             uuid.UUID
	ProjectID      uuid.UUID
	Name           string
	URL            string
	Method         string
	ExpectedStatus int
	Interval       int
	RetryCount     int
	Timeout        int
	Active         bool
}
