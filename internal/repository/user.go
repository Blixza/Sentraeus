package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
)

type CreateUserPayload struct {
	Email          string
	HashedPassword string
}

type UserRepository interface {
	CreateUser(ctx context.Context, user CreateUserPayload) (uuid.UUID, error)
	FindUserByID(ctx context.Context, id string) (model.User, error)
	FindUserByEmail(ctx context.Context, email string) (model.User, error)
}

var (
	ErrUserNotFound = errors.New("user not found")
)

type PostgresUserRepository struct {
	db *pgxpool.Conn
}

func (r PostgresUserRepository) CreateUser(ctx context.Context, user CreateUserPayload) (uuid.UUID, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create user PostgresUserRepository.CreateUser: %w", err)
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	query := `INSERT INTO users (email, hashed_password) VALUES ($1, $2) RETURNING id`

	var id uuid.UUID

	err = tx.QueryRow(ctx, query, user.Email, user.HashedPassword).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create user PostgresUserRepository.CreateUser: %w", err)
	}

	return id, nil
}

func (r PostgresUserRepository) FindUserByID(ctx context.Context, id string) (model.User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.User{}, fmt.Errorf("failed to find user PostgresUserRepository.FindUserByID: %w", err)
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	query := `SELECT id, email, created_at, hashed_password FROM users WHERE id = $1`

	var user model.User
	err = tx.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.CreatedAt, &user.HashedPassword)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}
		return model.User{}, fmt.Errorf("failed to find user PostgresUserRepository.FindUserByID: %w", err)
	}

	return user, nil
}

func (r PostgresUserRepository) FindUserByEmail(ctx context.Context, email string) (model.User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return model.User{}, fmt.Errorf("failed to find user PostgresUserRepository.FindUserByEmail: %w", err)
	}

	defer func(tx pgx.Tx, ctx context.Context) {
		_ = tx.Rollback(ctx)
	}(tx, ctx)

	query := `SELECT id, email, created_at, hashed_password FROM users WHERE email = $1`

	var user model.User
	err = tx.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.CreatedAt, &user.HashedPassword)
	if err != nil {
		return model.User{}, fmt.Errorf("failed to find user PostgresUserRepository.FindUserByEmail: %w", err)
	}

	return user, nil
}

func NewPostgresUserRepository(db *pgxpool.Conn) UserRepository {
	return PostgresUserRepository{db: db}
}
