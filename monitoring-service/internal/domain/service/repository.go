package service

import (
	"context"

	"github.com/google/uuid"
)

// Repository represents a repository for managing services.
//
//go:generate mockgen -source=repository.go -destination=../../../test/mocks/repository_mock.go -package=mocks
type Repository interface {
	Create(ctx context.Context, s *Service) error

	// GetByID retrieves a Service entity using its unique identifier.
	// Returns nil and an error if the service is not found or a database error occurs.
	GetByID(ctx context.Context, id uuid.UUID) (*Service, error)

	// Update modifies the existing record for the given Service entity in the data store.
	Update(ctx context.Context, s *Service) error

	// Delete removes the Service entity identified by the given ID from the data store.
	Delete(ctx context.Context, id uuid.UUID) error

	// ListActive retrieves all Service entities that are currently marked as Active (Active=true).
	ListActive(ctx context.Context) ([]*Service, error)

	// ExistsByProjectAndName checks does service exist by id or name.
	ExistsByProjectAndName(ctx context.Context, id uuid.UUID, name string) (bool, error)

	// GetAllServicesInProject returns all services in a project
	GetAllServicesInProject(ctx context.Context, projectID uuid.UUID) ([]*Service, error)
}
