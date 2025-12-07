// Package postgres provides a repository for managing service status history in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	statushistory "monitoring_service/internal/domain/status_history"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StatusHistoryRepo is a repository for managing service status history in PostgreSQL.
type StatusHistoryRepo struct {
	db *pgxpool.Pool
	sb sq.StatementBuilderType
}

// NewStatusHistoryPool creates a new instance of StatusHistoryRepo.
func NewStatusHistoryPool(db *pgxpool.Pool) *StatusHistoryRepo {
	return &StatusHistoryRepo{
		db: db,
		sb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

// Create creates a new service status history in the database.
func (r *StatusHistoryRepo) Create(
	ctx context.Context, h *statushistory.ServiceStatusHistory,
) error {
	query := r.sb.Insert("service_status_history").
		Columns("id", "service_id", "status", "response_time", "http_status", "checked_at").
		Values(h.ID, h.ServiceID, h.Status, h.ResponseTime, h.HTTPStatus, h.CheckedAt)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return fmt.Errorf("failed to build sql StatusHistoryRepo.Create: %w", err)
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return fmt.Errorf("failed to exec StatusHistoryRepo.Create: %w", err)
	}

	return nil
}

// ListByServiceID returns a list of service status history for a given service ID.
func (r *StatusHistoryRepo) ListByServiceID(
	ctx context.Context,
	serviceID uuid.UUID,
) (
	[]*statushistory.ServiceStatusHistory,
	error,
) {
	query := r.sb.Select("id", "service_id", "status", "response_time", "http_status", "checked_at").
		From("service_status_history").
		Where(sq.Eq{"service_id": serviceID}).
		OrderBy("checked_at DESC")

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build sql StatusHistoryRepo.ListByServiceID: %w", err)
	}

	rows, err := r.db.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query StatusHistoryRepo.ListByServiceID: %w", err)
	}
	defer rows.Close()

	var history []*statushistory.ServiceStatusHistory

	for rows.Next() {
		h := &statushistory.ServiceStatusHistory{} //nolint:exhaustruct

		err := rows.Scan(&h.ID, &h.ServiceID, &h.Status, &h.ResponseTime, &h.HTTPStatus, &h.CheckedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan StatusHistoryRepo.ListByServiceID: %w", err)
		}

		history = append(history, h)
	}

	return history, nil
}

// LastByServiceID returns the most recent service status history for a given service ID.
func (r *StatusHistoryRepo) LastByServiceID(ctx context.Context,
	serviceID uuid.UUID,
) (
	*statushistory.ServiceStatusHistory,
	error,
) {
	query := r.sb.
		Select("id", "service_id", "status", "response_time", "http_status", "checked_at").
		From("service_status_history").
		Where(sq.Eq{"service_id": serviceID}).
		OrderBy("checked_at DESC").
		Limit(1)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build sql StatusHistoryRepo.LastByServiceID: %w", err)
	}

	row := r.db.QueryRow(ctx, sqlStr, args...)

	h := &statushistory.ServiceStatusHistory{} //nolint:exhaustruct

	err = row.Scan(
		&h.ID, &h.ServiceID, &h.Status,
		&h.ResponseTime, &h.HTTPStatus, &h.CheckedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no rows found: %w", err)
		}

		return nil, fmt.Errorf("failed to scan StatusHistoryRepo.LastByServiceID: %w", err)
	}

	return h, nil
}
