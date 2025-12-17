package postgres

import (
	"context"
	"fmt"

	"monitoring_service/internal/domain/service"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ServiceRepo is a repository for managing services in PostgreSQL.
type ServiceRepo struct {
	db *pgxpool.Pool
}

// NewServiceRepo creates a new instance of ServiceRepo.
func NewServiceRepo(db *pgxpool.Pool) service.Repository {
	return &ServiceRepo{
		db: db,
	}
}

// Create creates a new service in the database.
func (r *ServiceRepo) Create(ctx context.Context, s *service.Service) error {
	query := `
		INSERT INTO services
		(project_id, name, url, method, expected_status, interval, retry_count, timeout, active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	row := r.db.QueryRow(
		ctx,
		query,
		s.ProjectID,
		s.Name,
		s.URL,
		s.Method,
		s.ExpectedStatus,
		s.Interval,
		s.RetryCount,
		s.Timeout,
		s.Active,
	)

	err := row.Scan(&s.ID)
	if err != nil {
		return fmt.Errorf("failed to scan ServiceRepo.Create: %w", err)
	}

	return nil
}

func (r *ServiceRepo) GetByID(ctx context.Context, id uuid.UUID) (*service.Service, error) {
	query := `
		SELECT id, project_id, name, url, method, expected_status, interval, retry_count, timeout, active
		FROM services
		WHERE id = $1
	`

	svc := service.Service{}

	err := r.db.QueryRow(ctx, query, id).Scan(
		&svc.ID,
		&svc.ProjectID,
		&svc.Name,
		&svc.URL,
		&svc.Method,
		&svc.ExpectedStatus,
		&svc.Interval,
		&svc.RetryCount,
		&svc.Timeout,
		&svc.Active,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query ServiceRepo.GetByID: %w", err)
	}

	return &svc, nil
}

// Update updates an existing service in the database.
func (r *ServiceRepo) Update(ctx context.Context, s *service.Service) error {
	query := `
		UPDATE services
		SET name = $1,
		    url = $2,
		    interval = $3,
		    retry_count = $4,
		    timeout = $5
		WHERE id = $6
	`

	_, err := r.db.Exec(
		ctx,
		query,
		s.Name,
		s.URL,
		s.Interval,
		s.RetryCount,
		s.Timeout,
		s.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to exec ServiceRepo.Update: %w", err)
	}

	return nil
}

// Delete deletes a service from the database.
func (r *ServiceRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		DELETE FROM services
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to exec ServiceRepo.Delete: %w", err)
	}

	return nil
}

// ListActive returns a list of all active services.
func (r *ServiceRepo) ListActive(ctx context.Context) ([]*service.Service, error) {
	query := `
		SELECT id, project_id, name, url, method, expected_status, interval, retry_count, timeout, active
		FROM services
		WHERE active = true
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query ServiceRepo.ListActive: %w", err)
	}
	defer rows.Close()

	var services []*service.Service

	for rows.Next() {
		s := &service.Service{} //nolint:exhaustruct

		err = rows.Scan(
			&s.ID,
			&s.ProjectID,
			&s.Name,
			&s.URL,
			&s.Method,
			&s.ExpectedStatus,
			&s.Interval,
			&s.RetryCount,
			&s.Timeout,
			&s.Active,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ServiceRepo.ListActive: %w", err)
		}

		services = append(services, s)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("rows iteration error ServiceRepo.ListActive: %w", err)
	}

	return services, nil
}

func (r *ServiceRepo) ExistsByProjectAndName(ctx context.Context, id uuid.UUID, name string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM services
			WHERE project_id = $1 AND name = $2
		)
	`

	exists := false
	err := r.db.QueryRow(ctx, query, id, name).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to query ServiceRepo.ExistsByProjectAndName: %w", err)
	}

	return exists, nil
}

func (r *ServiceRepo) GetAllServicesInProject(ctx context.Context, projectID uuid.UUID) ([]*service.Service, error) {
	query := `
		SELECT id, project_id, name, url, method, expected_status, interval, retry_count, timeout, active
		FROM services
		WHERE project_id = $1
	`

	rows, err := r.db.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query ServiceRepo.GetAllServicesInProject: %w", err)
	}
	defer rows.Close()

	var services []*service.Service

	for rows.Next() {
		s := &service.Service{} //nolint:exhaustruct

		err = rows.Scan(
			&s.ID,
			&s.ProjectID,
			&s.Name,
			&s.URL,
			&s.Method,
			&s.ExpectedStatus,
			&s.Interval,
			&s.RetryCount,
			&s.Timeout,
			&s.Active,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ServiceRepo.GetAllServicesInProject: %w", err)
		}

		services = append(services, s)
	}

	return services, nil
}
