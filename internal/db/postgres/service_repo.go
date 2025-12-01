package postgres

import (
	"context"
	"monitoring_service/internal/domain/service"

	sq "github.com/Masterminds/squirrel"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ServiceRepo struct {
	db *pgxpool.Pool
	sb sq.StatementBuilderType
}

func NewServiceRepo(db *pgxpool.Pool) *ServiceRepo {
	return &ServiceRepo{
		db: db,
		sb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (r *ServiceRepo) Create(ctx context.Context, s *service.Service) error {
	query := r.sb.Insert("services").
		Columns("id", "project_id", "name", "url", "method", "expected_status", "interval", "retry_count", "timeout", "active").
		Values(s.ID, s.ProjectID, s.Name, s.URL, s.Method, s.ExpectedStatus, s.Interval, s.RetryCount, s.Timeout, s.Active)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	return err
}

func (r *ServiceRepo) Update(ctx context.Context, s *service.Service) error {
	query := r.sb.Update("services").
		Set("name", s.Name).
		Set("url", s.URL).
		Set("interval", s.Interval).
		Set("retry_count", s.RetryCount).
		Set("timeout", s.Timeout)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	return err
}

func (r *ServiceRepo) Delete(ctx context.Context, s *service.Service) error {
	query := r.sb.Delete("services").
		Where(sq.Eq{"id": s.ID})

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	return err
}

func (r *ServiceRepo) ListActive(ctx context.Context) ([]*service.Service, error) {
	query := r.sb.Select("id", "project_id", "name", "url", "method", "expected_status", "interval", "retry_count", "timeout", "active").
		From("services").
		Where(sq.Eq{"active": true})

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []*service.Service
	for rows.Next() {
		s := &service.Service{}
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.Name, &s.URL, &s.Method, &s.ExpectedStatus, &s.Interval, &s.RetryCount, &s.Timeout, &s.Active); err != nil {
			return nil, err
		}
		services = append(services, s)
	}

	return services, nil
}
