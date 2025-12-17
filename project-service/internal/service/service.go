// Package service provides the interface for project-related operations
package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/repository"
	"gitlab.crja72.ru/11-go/sentraeus/shared/grpcclient"
)

var (
	// ErrOnlyOwnerCanDeleteProject is returned when a user is not the owner of a project.
	ErrOnlyOwnerCanDeleteProject = errors.New("only owner can delete project")
)

// ProjectService defines the interface for project-related operations.
//
//go:generate mockgen -source=service.go -destination=mocks/service.go
type ProjectService interface {
	Create(ctx context.Context, createdBy uuid.UUID, project model.Project) error
	Delete(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) error
	FindAllByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error)
	FindByID(ctx context.Context, projectID uuid.UUID) (model.Project, error)

	AddMember(ctx context.Context, projectID uuid.UUID, member model.Member) error
	RemoveMember(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error
	GetMember(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) (model.Member, error)

	GetServicesInProject(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) ([]model.Service, error)
}

// ProjectServicePostgres implements the ProjectService interface using a Postgres repository.
type ProjectServicePostgres struct {
	projectRepository repository.ProjectRepository
	monitoringService grpcclient.MonitoringGRPC
}

// NewProjectServicePostgres creates a new ProjectServicePostgres.
func NewProjectServicePostgres(
	projectRepository repository.ProjectRepository,
	monitoringService grpcclient.MonitoringGRPC,
) *ProjectServicePostgres {
	return &ProjectServicePostgres{
		projectRepository: projectRepository,
		monitoringService: monitoringService,
	}
}

// Create creates a new project.
func (s *ProjectServicePostgres) Create(ctx context.Context, createdBy uuid.UUID, project model.Project) error {
	err := s.projectRepository.Create(ctx, createdBy, project)
	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	return nil
}

// Delete deletes a project.
func (s *ProjectServicePostgres) Delete(ctx context.Context, userID uuid.UUID, projectID uuid.UUID) error {
	member, err := s.GetMember(ctx, projectID, userID)
	if err != nil {
		return fmt.Errorf("failed to get member: %w", err)
	}

	if member.Role != "owner" {
		return ErrOnlyOwnerCanDeleteProject
	}

	err = s.projectRepository.Delete(ctx, projectID)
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

// FindByID returns a project by ID.
func (s *ProjectServicePostgres) FindByID(ctx context.Context, projectID uuid.UUID) (model.Project, error) {
	project, err := s.projectRepository.FindByID(ctx, projectID)
	if err != nil {
		return model.Project{}, fmt.Errorf("failed to find project: %w", err)
	}

	return project, nil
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

// GetMember returns a member by project ID and user ID.
func (s *ProjectServicePostgres) GetMember(
	ctx context.Context,
	projectID uuid.UUID,
	userID uuid.UUID,
) (model.Member, error) {
	member, err := s.projectRepository.GetMember(ctx, projectID, userID)
	if err != nil {
		return model.Member{}, fmt.Errorf("failed to get member: %w", err)
	}

	return member, nil
}

// GetServicesInProject returns all services in a project.
func (s *ProjectServicePostgres) GetServicesInProject(
	ctx context.Context,
	projectID uuid.UUID,
	userID uuid.UUID,
) ([]model.Service, error) {
	if userID != uuid.Nil {
		_, err := s.GetMember(ctx, projectID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to get member: %w", err)
		}
	}

	services, err := s.monitoringService.ListServicesInProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to list services in project: %w", err)
	}

	res := make([]model.Service, len(services))
	for i, s := range services {
		id, err := uuid.Parse(s.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to parse service id: %w", err)
		}

		res[i] = model.Service{
			ID:             id,
			ProjectID:      projectID,
			Name:           s.Name,
			URL:            s.URL,
			Method:         s.Method,
			ExpectedStatus: s.ExpectedStatus,
			Interval:       s.Interval,
			RetryCount:     s.RetryCount,
			Timeout:        s.Timeout,
			Active:         s.Active,
		}
	}

	return res, nil
}
