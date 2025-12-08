// Package repository provides a repository for projects.
package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/project-service/internal/model"
)

var (
	// ErrProjectNotFound is returned when a project is not found in the repository.
	ErrProjectNotFound = errors.New("project not found")
)

// ProjectRepository is a repository for projects.
type ProjectRepository interface {
	Create(ctx context.Context, project model.Project) error
	Delete(ctx context.Context, projectID uuid.UUID) error
	FindAllByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error)

	AddMember(ctx context.Context, projectID uuid.UUID, member model.Member) error
	RemoveMember(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error
}

var _ ProjectRepository = (*PostgresProjectRepository)(nil)

// PostgresProjectRepository is a Postgres repository for projects.
type PostgresProjectRepository struct {
	db *pgxpool.Pool
}

// NewPostgresProjectRepository creates a new PostgresProjectRepository.
func NewPostgresProjectRepository(db *pgxpool.Pool) *PostgresProjectRepository {
	return &PostgresProjectRepository{db: db}
}

// Create creates a new project.
func (r *PostgresProjectRepository) Create(ctx context.Context, project model.Project) error {
	query := `INSERT INTO projects (name) VALUES ($1)`

	_, err := r.db.Exec(ctx, query, project.Name)
	if err != nil {
		return fmt.Errorf("failed to exec PostgresProjectRepository.Create: %w", err)
	}

	return nil
}

// Delete deletes a project.
// If the project is not found, ErrProjectNotFound is returned.
func (r *PostgresProjectRepository) Delete(ctx context.Context, projectID uuid.UUID) error {
	query := `DELETE FROM projects WHERE id = $1`

	_, err := r.db.Exec(ctx, query, projectID)
	if err != nil {
		var pgErr *pgconn.PgError

		ok := errors.As(err, &pgErr)

		if ok && pgErr.Code == "23503" {
			return ErrProjectNotFound
		}

		return fmt.Errorf("failed to exec PostgresProjectRepository.Delete: %w", err)
	}

	return nil
}

// FindAllByUserID returns all projects for a user.
func (r *PostgresProjectRepository) FindAllByUserID(ctx context.Context, userID uuid.UUID) ([]model.Project, error) {
	query := `SELECT id, name FROM projects WHERE user_id = $1`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to exec PostgresProjectRepository.FindAllByUserID: %w", err)
	}

	var projects []model.Project

	for rows.Next() {
		var project model.Project

		err := rows.Scan(&project.ID, &project.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan PostgresProjectRepository.FindAllByUserID: %w", err)
		}

		projects = append(projects, project)
	}

	return projects, nil
}

// AddMember adds a member to a project.
func (r *PostgresProjectRepository) AddMember(ctx context.Context, projectID uuid.UUID, member model.Member) error {
	query := `INSERT INTO members (project_id, user_id, role) VALUES ($1, $2, $3)`

	_, err := r.db.Exec(ctx, query, projectID, member.UserID, member.Role)
	if err != nil {
		return fmt.Errorf("failed to exec PostgresProjectRepository.AddMember: %w", err)
	}

	return nil
}

// RemoveMember removes a member from a project.
// If the project is not found, ErrProjectNotFound is returned.
func (r *PostgresProjectRepository) RemoveMember(ctx context.Context, projectID uuid.UUID, userID uuid.UUID) error {
	query := `DELETE FROM members WHERE project_id = $1 AND user_id = $2`

	_, err := r.db.Exec(ctx, query, projectID, userID)
	if err != nil {
		var pgErr *pgconn.PgError

		ok := errors.As(err, &pgErr)

		if ok && pgErr.Code == "23503" {
			return ErrProjectNotFound
		}

		return fmt.Errorf("failed to exec PostgresProjectRepository.RemoveMember: %w", err)
	}

	return nil
}
