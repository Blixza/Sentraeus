package service

import "github.com/google/uuid"

// ServicesRepository represents a repository for managing services.
type ServicesRepository interface {
	Create(s *Service) error
	GetByID(id uuid.UUID) (*Service, error)
	Update(s *Service) error
	Delete(id uuid.UUID) error
	ListActive() ([]*Service, error)
}
