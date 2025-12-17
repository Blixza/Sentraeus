// Package repository provides data access layer implementations.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/model"
)

var (
	// ErrSessionNotFound is returned when a session is not found in the repository.
	ErrSessionNotFound = errors.New("session not found")
)

// SessionRepository defines the interface for session data operations.
//
//go:generate mockgen -source session.go -destination=mocks/session.go -package=mockrepo
type SessionRepository interface {
	CreateSession(ctx context.Context, session model.Session) (uuid.UUID, error)
	GetSessionByToken(ctx context.Context, token string) (model.Session, error)
	DeleteSession(ctx context.Context, id uuid.UUID) error
	ExtendSession(ctx context.Context, id uuid.UUID, amount time.Time) error
	GetSessionByID(ctx context.Context, id uuid.UUID) (model.Session, error)
}

// PostgresSessionRepository is the PostgreSQL implementation of SessionRepository.
type PostgresSessionRepository struct {
	db *pgxpool.Pool
}

// NewPostgresSessionRepository creates a new instance of PostgresSessionRepository.
func NewPostgresSessionRepository(db *pgxpool.Pool) *PostgresSessionRepository {
	return &PostgresSessionRepository{db: db}
}

// CreateSession creates a new session and returns its ID.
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

// GetSessionByToken retrieves a session by its token.
// Returns ErrSessionNotFound if the session does not exist.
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
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Session{}, ErrSessionNotFound
		}

		return model.Session{}, fmt.Errorf("PostgresSessionRepository.FindSessionByToken: %w", err)
	}

	return s, nil
}

// DeleteSession removes a session by its ID.
func (r *PostgresSessionRepository) DeleteSession(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM sessions WHERE id = $1`

	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("PostgresSessionRepository.DeleteSession: %w", err)
	}

	return nil
}

// ExtendSession updates the created_at timestamp of a session to extend its validity.
func (r *PostgresSessionRepository) ExtendSession(ctx context.Context, id uuid.UUID, newTime time.Time) error {
	query := `UPDATE sessions SET created_at = $1 WHERE id = $2`

	_, err := r.db.Exec(ctx, query, newTime, id)
	if err != nil {
		return fmt.Errorf("PostgresSessionRepository.ExtendSession: %w", err)
	}

	return nil
}

// GetSessionByID retrieves a session by its ID.
// Returns ErrSessionNotFound if the session does not exist.
func (r *PostgresSessionRepository) GetSessionByID(ctx context.Context, id uuid.UUID) (model.Session, error) {
	query := `SELECT id, user_id, session_token, created_at 
			  FROM sessions WHERE id = $1`

	var s model.Session

	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID,
		&s.UserID,
		&s.HashedToken,
		&s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Session{}, ErrSessionNotFound
		}

		return model.Session{}, fmt.Errorf("PostgresSessionRepository.FindSessionByID: %w", err)
	}

	return s, nil
}
