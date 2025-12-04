package service

import "github.com/google/uuid"

type ServiceRepository interface {
	Create(s *Service) error
	GetByID(id uuid.UUID) (*Service, error)
	Update(s *Service) error
	Delete(id uuid.UUID) error
	ListActive() ([]*Service, error)
}