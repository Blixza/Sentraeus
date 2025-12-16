package repository

import (
	"context"
	"fmt"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/repository/postgres"
)

type Repository interface {
	SaveUser(ctx context.Context, user *domain.User) error
	GetUser(ctx context.Context, chatID int64) (*domain.User, error)
	DeleteUser(ctx context.Context, chatID int64) error

	SaveService(ctx context.Context, service *domain.Service) error
	GetUserServices(ctx context.Context, chatID int64) ([]*domain.Service, error)
	GetAllServices(ctx context.Context, urlProjects, urlServices, token string) ([]*domain.Service, error)

	Close() error
}

func NewPostgresRepository(ctx context.Context, databaseURL string) (Repository, error) {
	repo, err := postgres.NewPostgresRepo(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create postgres repository: %w", err)
	}

	return repo, nil
}
