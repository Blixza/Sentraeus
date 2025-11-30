package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
)

type SessionRepository interface {
	CreateSession(ctx context.Context, session model.Session) (uuid.UUID, error)
	FindSessionByID(ctx context.Context, id string) (model.Session, error)
	DeleteSession(ctx context.Context, id string) error
	ExtendSession(ctx context.Context, id string, amount time.Time) error
}

type PostgresSessionRepository struct {
	db *pgxpool.Conn
}

func (r PostgresSessionRepository) CreateSession(ctx context.Context, session model.Session) (uuid.UUID, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create session PostgresSessionRepository.CreateSession: %w", err)
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	query := `INSERT INTO sessions (user_id, session_token) VALUES ($1, $2) RETURNING id`

	var id uuid.UUID

	err = tx.QueryRow(ctx, query, session.UserID, session.HashedToken).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create session PostgresSessionRepository.CreateSession: %w", err)
	}

	return id, nil
}

func (r PostgresSessionRepository) FindSessionByID(ctx context.Context, id string) (model.Session, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.Session{}, fmt.Errorf("failed to find session PostgresSessionRepository.FindSessionByID: %w", err)
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	query := `SELECT id, user_id, session_token FROM sessions WHERE id = $1`

	var session model.Session

	err = tx.QueryRow(ctx, query, id).Scan(&session.ID, &session.UserID, &session.HashedToken)
	if err != nil {
		return model.Session{}, fmt.Errorf("failed to find session PostgresSessionRepository.FindSessionByID: %w", err)
	}

	return session, nil
}

func (r PostgresSessionRepository) DeleteSession(ctx context.Context, id string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete session PostgresSessionRepository.DeleteSession: %w", err)
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	query := `DELETE FROM sessions WHERE id = $1`

	_, err = tx.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete session PostgresSessionRepository.DeleteSession: %w", err)
	}

	return nil
}

func (r PostgresSessionRepository) ExtendSession(ctx context.Context, id string, amount time.Time) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to extend session PostgresSessionRepository.ExtendSession: %w", err)
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	query := `UPDATE sessions SET created_at = $1 WHERE id = $2`

	_, err = tx.Exec(ctx, query, amount, id)
	if err != nil {
		return fmt.Errorf("failed to extend session PostgresSessionRepository.ExtendSession: %w", err)
	}

	return nil
}

func NewPostgresSessionRepository(db *pgxpool.Conn) SessionRepository {
	return PostgresSessionRepository{db: db}
}
