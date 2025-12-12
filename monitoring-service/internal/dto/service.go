package dto

import "github.com/google/uuid"

// CreateServiceRequest represents the request payload for creating a service.
type CreateServiceRequest struct {
	ID             uuid.UUID `json:"id" validate:"uuid4"`
	ProjectID      uuid.UUID `json:"project-id" validate:"required,uuid4"`
	Name           string    `json:"name" validate:"required,min=1,max=100"`
	URL            string    `json:"url" validate:"required,url"`
	Method         string    `json:"method" validate:"required,oneof=GET POST"`
	ExpectedStatus int       `json:"expected-status" validate:"required,min=100,max=599"`
	Interval       int       `json:"interval" validate:"required,min=30,max=86400"`
	RetryCount     int       `json:"retry-count" validate:"required,min=0,max=10"`
	Timeout        int       `json:"timeout" validate:"required,min=1,max=300"`
}

// UpdateServiceRequest represents the request payload for updating a service.
type UpdateServiceRequest struct {
	ID         uuid.UUID `json:"id" validate:"required,uuid4"`
	Name       string    `json:"name" validate:"required,min=1,max=100"`
	URL        string    `json:"url" validate:"required,url"`
	Interval   int       `json:"interval" validate:"required,min=30,max=86400"`
	RetryCount int       `json:"retry-count" validate:"required,min=0,max=10"`
	Timeout    int       `json:"timeout" validate:"required,min=1,max=300"`
}

// DeleteServiceRequest represents the request payload for deleting a service.
type DeleteServiceRequest struct {
	ID uuid.UUID `json:"id" validate:"required,uuid4"`
}