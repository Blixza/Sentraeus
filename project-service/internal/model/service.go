package model

import "github.com/google/uuid"

// Service represents a service.
type Service struct {
	ID             uuid.UUID `json:"id"`
	ProjectID      uuid.UUID `json:"projectId"`
	Name           string    `json:"name"`
	URL            string    `json:"url"`
	Method         string    `json:"method"`
	ExpectedStatus int       `json:"expectedStatus"`
	Interval       int       `json:"interval"`
	RetryCount     int       `json:"retryCount"`
	Timeout        int       `json:"timeout"`
	Active         bool      `json:"active"`
}
