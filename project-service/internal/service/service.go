// Package service provides the interface for project-related operations
package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/repository"
)

// ProjectService defines the interface for project-related operations.
type ProjectService interface {
	Create(ctx context.Context, project model.Project) error
	Delete(ctx context.Context, projectID uuid.UUID) error
	FindAllByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error)

	AddMember(ctx context.Context, projectID uuid.UUID, member model.Member) error
	RemoveMember(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error
}

// ProjectServicePostgres implements the ProjectService interface using a Postgres repository.
type ProjectServicePostgres struct {
	projectRepository repository.ProjectRepository
}

// NewProjectServicePostgres creates a new ProjectServicePostgres.
func NewProjectServicePostgres(projectRepository repository.ProjectRepository) *ProjectServicePostgres {
	return &ProjectServicePostgres{projectRepository: projectRepository}
}

// Create creates a new project.
func (s *ProjectServicePostgres) Create(ctx context.Context, project model.Project) error {
	err := s.projectRepository.Create(ctx, project)
	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	return nil
}

// Delete deletes a project.
func (s *ProjectServicePostgres) Delete(ctx context.Context, projectID uuid.UUID) error {
	err := s.projectRepository.Delete(ctx, projectID)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	return nil
}

// FindAllByUserID returns all projects for a user.
func (s *ProjectServicePostgres) FindAllByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error) {
	projects, err := s.projectRepository.FindAllByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to find projects: %w", err)
	}

	return projects, nil
}

// AddMember adds a member to a project.
func (s *ProjectServicePostgres) AddMember(ctx context.Context, projectID uuid.UUID, member model.Member) error {
	err := s.projectRepository.AddMember(ctx, projectID, member)
	if err != nil {
		return fmt.Errorf("failed to add member: %w", err)
	}

	return nil
}

// RemoveMember removes a member from a project.
func (s *ProjectServicePostgres) RemoveMember(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	err := s.projectRepository.RemoveMember(ctx, projectID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove member: %w", err)
	}

	return nil
}
