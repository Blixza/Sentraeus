package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
)

var (
	ErrSessionNotFound = errors.New("session not found")
)

//go:generate mockgen -source session.go -destination=mocks/session.go -package=mockrepo
type SessionRepository interface {
	CreateSession(ctx context.Context, session model.Session) (uuid.UUID, error)
	GetSessionByToken(ctx context.Context, token string) (model.Session, error)
	DeleteSession(ctx context.Context, id uuid.UUID) error
	ExtendSession(ctx context.Context, id uuid.UUID, amount time.Time) error
}

type PostgresSessionRepository struct {
	db *pgxpool.Pool
}

func (r *PostgresSessionRepository) CreateSession(ctx context.Context, session model.Session) (uuid.UUID, error) {
	query := `INSERT INTO sessions (user_id, session_token) 
			  VALUES ($1, $2) RETURNING id`

	var id uuid.UUID

	err := r.db.QueryRow(ctx, query, session.UserID, session.HashedToken).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("PostgresSessionRepository.CreateSession: %w", err)
	}

	return id, nil
}

func (r *PostgresSessionRepository) GetSessionByToken(ctx context.Context, token string) (model.Session, error) {
	query := `SELECT id, user_id, session_token, created_at 
			  FROM sessions WHERE session_token = $1`

	var s model.Session

	err := r.db.QueryRow(ctx, query, token).Scan(
		&s.ID,
		&s.UserID,
		&s.HashedToken,
		&s.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return model.Session{}, ErrSessionNotFound
		}
		return model.Session{}, fmt.Errorf("PostgresSessionRepository.FindSessionByToken: %w", err)
	}

	return s, nil
}

func (r *PostgresSessionRepository) DeleteSession(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM sessions WHERE id = $1`

	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("PostgresSessionRepository.DeleteSession: %w", err)
	}

	return nil
}

func (r *PostgresSessionRepository) ExtendSession(ctx context.Context, id uuid.UUID, newTime time.Time) error {
	query := `UPDATE sessions SET created_at = $1 WHERE id = $2`

	_, err := r.db.Exec(ctx, query, newTime, id)
	if err != nil {
		return fmt.Errorf("PostgresSessionRepository.ExtendSession: %w", err)
	}

	return nil
}

func NewPostgresSessionRepository(db *pgxpool.Pool) SessionRepository {
	return &PostgresSessionRepository{db: db}
}
