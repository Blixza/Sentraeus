package dto

import "github.com/google/uuid"

// CreateServiceRequest represents the request payload for creating a service.
type CreateServiceRequest struct {
	ProjectID      uuid.UUID `json:"projectId" validate:"required,uuid4"`
	Name           string    `json:"name" validate:"required,min=1,max=100"`
	URL            string    `json:"url" validate:"required,url"`
	Method         string    `json:"method" validate:"required,oneof=GET POST"`
	ExpectedStatus int       `json:"expectedStatus" validate:"required,min=100,max=599"`
	Interval       int       `json:"interval" validate:"required,min=30,max=86400"`
	RetryCount     int       `json:"retryCount" validate:"required,min=0,max=10"`
	Timeout        int       `json:"timeout" validate:"required,min=1,max=300"`
}

// UpdateServiceRequest represents the request payload for updating a service.
type UpdateServiceRequest struct {
	Name       string `json:"name" validate:"required,min=1,max=100"`
	URL        string `json:"url" validate:"required,url"`
	Interval   int    `json:"interval" validate:"required,min=30,max=86400"`
	RetryCount int    `json:"retryCount" validate:"required,min=0,max=10"`
	Timeout    int    `json:"timeout" validate:"required,min=1,max=300"`
}
