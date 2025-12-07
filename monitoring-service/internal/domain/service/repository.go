package service

import "github.com/google/uuid"

// Repository defines the interface for data access operations related to Service entities.
// Implementations of this interface are responsible for interacting with the underlying data store,
// such as a PostgreSQL database.
type Repository interface {
	// Create persists a new Service entity to the data store.
	Create(s *Service) error

	// GetByID retrieves a Service entity using its unique identifier.
	// Returns nil and an error if the service is not found or a database error occurs.
	GetByID(id uuid.UUID) (*Service, error)

	// Update modifies the existing record for the given Service entity in the data store.
	Update(s *Service) error

	// Delete removes the Service entity identified by the given ID from the data store.
	Delete(id uuid.UUID) error

	// ListActive retrieves all Service entities that are currently marked as Active (Active=true).
	ListActive() ([]*Service, error)
}