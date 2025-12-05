package postgres

import (
	"context"
	"fmt"
	"monitoring_service/internal/domain/service"

	sq "github.com/Masterminds/squirrel"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ServiceRepo is a repository for managing services in PostgreSQL.
type ServiceRepo struct {
	db *pgxpool.Pool
	sb sq.StatementBuilderType
}

// NewServiceRepo creates a new instance of ServiceRepo.
func NewServiceRepo(db *pgxpool.Pool) *ServiceRepo {
	return &ServiceRepo{
		db: db,
		sb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

// Create creates a new service in the database.
func (r *ServiceRepo) Create(ctx context.Context, s *service.Service) error {
	query := r.sb.Insert("services").
		Columns("id",
			"project_id",
			"name",
			"url",
			"method",
			"expected_status",
			"interval",
			"retry_count",
			"timeout",
			"active",
		).
		Values(s.ID,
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

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build sql ServiceRepo.Create: %w", err)
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return fmt.Errorf("failed to exec ServiceRepo.Create: %w", err)
	}

	return nil
}

// Update updates an existing service in the database.
func (r *ServiceRepo) Update(ctx context.Context, s *service.Service) error {
	query := r.sb.Update("services").
		Set("name", s.Name).
		Set("url", s.URL).
		Set("interval", s.Interval).
		Set("retry_count", s.RetryCount).
		Set("timeout", s.Timeout)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build sql ServiceRepo.Update: %w", err)
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return fmt.Errorf("failed to exec ServiceRepo.Update: %w", err)
	}

	return nil
}

// Delete deletes a service from the database.
func (r *ServiceRepo) Delete(ctx context.Context, s *service.Service) error {
	query := r.sb.Delete("services").
		Where(sq.Eq{"id": s.ID})

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build sql ServiceRepo.Delete: %w", err)
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return fmt.Errorf("failed to exec ServiceRepo.Delete: %w", err)
	}

	return nil
}

// ListActive returns a list of all active services.
func (r *ServiceRepo) ListActive(ctx context.Context) ([]service.Service, error) {
	query := r.sb.Select("id",
		"project_id",
		"name",
		"url",
		"method",
		"expected_status",
		"interval",
		"retry_count",
		"timeout",
		"active",
	).
		From("services").
		Where(sq.Eq{"active": true})

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build sql ServiceRepo.ListActive: %w", err)
	}

	rows, err := r.db.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query ServiceRepo.ListActive: %w", err)
	}
	defer rows.Close()

	var services []service.Service

	for rows.Next() {
		//nolint:exhaustruct
		s := service.Service{}

		err := rows.Scan(
			&s.ID,
			&s.ProjectID,
			&s.Name,
			&s.URL,
			&s.Method,
			&s.ExpectedStatus,
			&s.Interval,
			&s.RetryCount,
			&s.Timeout,
			&s.Active)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ServiceRepo.ListActive: %w", err)
		}

		services = append(services, s)
	}

	return services, nil
}
