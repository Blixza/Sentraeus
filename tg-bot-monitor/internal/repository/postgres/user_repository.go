package postgres

import (
	"context"
	"time"

	"tg-bot-monitor/internal/domain"
	"tg-bot-monitor/internal/logger"

	"go.uber.org/zap"
)

func (r *PostgresRepository) SaveUser(ctx context.Context, user *domain.User) error {
	log := logger.LoggerFromContext(ctx)

	// Заглушка
	log.Info("⚠️ MOCK: Saving user (simulated)",
		zap.Int64("chat_id", user.ChatID),
		zap.Int("token_length", len(user.Token)),
	)

	return nil
}

func (r *PostgresRepository) GetUser(ctx context.Context, chatID int64) (*domain.User, error) {
	log := logger.LoggerFromContext(ctx)

	// Заглушка
	log.Info("⚠️ MOCK: Getting user (simulated)",
		zap.Int64("chat_id", chatID),
	)

	return &domain.User{
		ChatID:    chatID,
		Token:     "mock_token_for_testing",
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now(),
	}, nil
}

func (r *PostgresRepository) DeleteUser(ctx context.Context, chatID int64) error {
	log := logger.LoggerFromContext(ctx)

	// Заглушка
	log.Info("⚠️ MOCK: Deleting user (simulated)",
		zap.Int64("chat_id", chatID),
	)

	return nil
}
