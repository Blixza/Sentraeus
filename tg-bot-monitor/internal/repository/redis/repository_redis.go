package repository_redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisRepository struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisRepository(ctx context.Context, redisURL string, ttl time.Duration) (*RedisRepository, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis URL: %w", err)
	}

	client := redis.NewClient(opts)

	// Проверяем подключение
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisRepository{
		client: client,
		ttl:    ttl,
	}, nil
}

func (r *RedisRepository) SaveTokenMapping(ctx context.Context, token string, chatID int64) error {
	key := fmt.Sprintf("token:%s", token)

	// Сохраняем с TTL (например, 30 дней)
	return r.client.Set(ctx, key, chatID, r.ttl).Err()
}

func (r *RedisRepository) GetChatIDByToken(ctx context.Context, token string) (int64, error) {
	key := fmt.Sprintf("token:%s", token)

	val, err := r.client.Get(ctx, key).Int64()
	if err != nil {
		if err == redis.Nil {
			return 0, fmt.Errorf("token not found")
		}
		return 0, fmt.Errorf("failed to get chat ID: %w", err)
	}

	return val, nil
}

func (r *RedisRepository) DeleteToken(ctx context.Context, token string) error {
	key := fmt.Sprintf("token:%s", token)
	return r.client.Del(ctx, key).Err()
}

func (r *RedisRepository) SaveUserServices(ctx context.Context, chatID int64, services []string) error {
	key := fmt.Sprintf("user_services:%d", chatID)

	data, err := json.Marshal(services)
	if err != nil {
		return fmt.Errorf("failed to marshal services: %w", err)
	}

	// Сохраняем список сервисов пользователя с тем же TTL
	return r.client.Set(ctx, key, data, r.ttl).Err()
}

func (r *RedisRepository) GetUserServices(ctx context.Context, chatID int64) ([]string, error) {
	key := fmt.Sprintf("user_services:%d", chatID)

	val, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to get user services: %w", err)
	}

	var services []string
	if err := json.Unmarshal(val, &services); err != nil {
		return nil, fmt.Errorf("failed to unmarshal services: %w", err)
	}

	return services, nil
}

func (r *RedisRepository) DeleteUserServices(ctx context.Context, chatID int64) error {
	key := fmt.Sprintf("user_services:%d", chatID)
	return r.client.Del(ctx, key).Err()
}

// Дополнительный метод: получение всех токенов (для отладки)
func (r *RedisRepository) GetAllTokens(ctx context.Context) (map[string]int64, error) {
	pattern := "token:*"

	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get token keys: %w", err)
	}

	result := make(map[string]int64)
	for _, key := range keys {
		token := key[len("token:"):]
		chatID, err := r.client.Get(ctx, key).Int64()
		if err == nil {
			result[token] = chatID
		}
	}

	return result, nil
}

// Дополнительный метод: получение всех пользователей с сервисами
func (r *RedisRepository) GetAllUsersWithServices(ctx context.Context) (map[int64][]string, error) {
	pattern := "user_services:*"

	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user services keys: %w", err)
	}

	result := make(map[int64][]string)
	for _, key := range keys {
		// Извлекаем chat_id из ключа
		var chatID int64
		_, err := fmt.Sscanf(key, "user_services:%d", &chatID)
		if err != nil {
			continue
		}

		services, err := r.GetUserServices(ctx, chatID)
		if err == nil {
			result[chatID] = services
		}
	}

	return result, nil
}

func (r *RedisRepository) Close() error {
	return r.client.Close()
}

// internal/repository/redis_repository.go
func (r *RedisRepository) SaveUserIDMapping(ctx context.Context, userID, chatID int64) error {
	key := fmt.Sprintf("user_id:%d", userID)
	return r.client.Set(ctx, key, chatID, r.ttl).Err()
}

func (r *RedisRepository) GetChatIDByUserID(ctx context.Context, userID int64) (int64, error) {
	key := fmt.Sprintf("user_id:%d", userID)

	val, err := r.client.Get(ctx, key).Int64()
	if err != nil {
		if err == redis.Nil {
			return 0, fmt.Errorf("user_id not found")
		}
		return 0, fmt.Errorf("failed to get chat ID by user_id: %w", err)
	}

	return val, nil
}
