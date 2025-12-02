package postgres

import (
	"context"
	"errors"
	statushistory "monitoring_service/internal/domain/status_history"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StatusHistoryRepo struct {
	db *pgxpool.Pool
	sb sq.StatementBuilderType
}

func NewStatusHistoryPool(db *pgxpool.Pool) *StatusHistoryRepo {
	return &StatusHistoryRepo{
		db: db,
		sb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (r *StatusHistoryRepo) Create(ctx context.Context, h *statushistory.ServiceStatusHistory) error {
	query := r.sb.Insert("service_status_history").
        Columns("id", "service_id", "status", "response_time", "http_status", "checked_at").
        Values(h.ID, h.ServiceID, h.Status, h.ResponseTime, h.HTTPStatus, h.CheckedAt)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return err
	}

	_, err = r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return err
	}

	return nil
}

func (r *StatusHistoryRepo) ListByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*statushistory.ServiceStatusHistory, error) {
	query := r.sb.Select("id", "service_id", "status", "response_time", "http_status", "checked_at").
        From("service_status_history").
        Where(sq.Eq{"service_id": serviceID}).
        OrderBy("checked_at DESC")

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []*statushistory.ServiceStatusHistory
	for rows.Next() {
		h := &statushistory.ServiceStatusHistory{}
		if err := rows.Scan(&h.ID, &h.ServiceID, &h.Status, &h.ResponseTime, &h.HTTPStatus, &h.CheckedAt); err != nil {
            return nil, err
        }
        history = append(history, h)
	}

	return history, nil
}

func (r *StatusHistoryRepo) LastByServiceID(ctx context.Context, serviceID uuid.UUID) (*statushistory.ServiceStatusHistory, error) {
	query := r.sb.
        Select("id", "service_id", "status", "response_time", "http_status", "checked_at").
        From("service_status_history").
        Where(sq.Eq{"service_id": serviceID}).
        OrderBy("checked_at DESC").
        Limit(1)

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}

	row := r.db.QueryRow(ctx, sqlStr, args...)

	h := &statushistory.ServiceStatusHistory{}
	err = row.Scan(
        &h.ID, &h.ServiceID, &h.Status,
        &h.ResponseTime, &h.HTTPStatus, &h.CheckedAt,
    )
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return h, nil
}