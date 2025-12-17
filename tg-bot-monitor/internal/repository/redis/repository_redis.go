// Package repository_redis contains Redis repository.
package repository_redis

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisRepository is a Redis repository.
type RedisRepository struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisRepository creates a new RedisRepository.
func NewRedisRepository(ctx context.Context, redisURL string, ttl time.Duration) (*RedisRepository, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis URL: %w", err)
	}

	client := redis.NewClient(opts)

	// Проверяем подключение
	err = client.Ping(ctx).Err()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisRepository{
		client: client,
		ttl:    ttl,
	}, nil
}

// AddUserService adds the chat ID associated with a specific token.
func (r *RedisRepository) AddUserService(
	ctx context.Context,
	chatID int64,
	service string,
) error {
	key := fmt.Sprintf("user:%d:services", chatID)

	err := r.client.SAdd(ctx, key, service).Err()
	if err != nil {
		return fmt.Errorf("failed to add user service: %w", err)
	}

	return nil
}

// AddServiceSubscriber adds the chat ID associated with a specific token.
func (r *RedisRepository) AddServiceSubscriber(
	ctx context.Context,
	service string,
	chatID int64,
) error {
	key := fmt.Sprintf("service:%s:users", service)

	err := r.client.SAdd(ctx, key, chatID).Err()
	if err != nil {
		return fmt.Errorf("failed to add service subscriber: %w", err)
	}

	return nil
}

// GetServiceSubscribers returns the chat ID associated with a specific token.
func (r *RedisRepository) GetServiceSubscribers(
	ctx context.Context,
	service string,
) ([]int64, error) {
	key := fmt.Sprintf("service:%s:users", service)

	members, err := r.client.SMembers(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get service subscribers: %w", err)
	}

	result := make([]int64, 0, len(members))
	for _, m := range members {
		id, err := strconv.ParseInt(m, 10, 64)
		if err == nil {
			result = append(result, id)
		}
	}

	return result, nil
}

// GetUserServices returns the chat ID associated with a specific token.
func (r *RedisRepository) GetUserServices(
	ctx context.Context,
	chatID int64,
) ([]string, error) {
	key := fmt.Sprintf("user:%d:services", chatID)

	res, err := r.client.SMembers(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user services: %w", err)
	}

	return res, nil
}

// ClearUserServices deletes the chat ID associated with a specific token.
func (r *RedisRepository) ClearUserServices(
	ctx context.Context,
	chatID int64,
) error {
	key := fmt.Sprintf("user:%d:services", chatID)

	err := r.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to clear user services: %w", err)
	}

	return nil
}

// RemoveServiceSubscriber removes the chat ID associated with a specific token.
func (r *RedisRepository) RemoveServiceSubscriber(
	ctx context.Context,
	service string,
	chatID int64,
) error {
	key := fmt.Sprintf("service:%s:users", service)

	err := r.client.SRem(ctx, key, chatID).Err()
	if err != nil {
		return fmt.Errorf("failed to remove service subscriber: %w", err)
	}

	return nil
}

// SaveTokenMapping saves mapping between token and chat ID.
func (r *RedisRepository) SaveTokenMapping(ctx context.Context, token string, chatID int64) error {
	key := "token:" + token

	err := r.client.Set(ctx, key, chatID, r.ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to save token mapping: %w", err)
	}

	return nil
}

// GetChatIDByToken returns the chat ID associated with a specific token.
func (r *RedisRepository) GetChatIDByToken(ctx context.Context, token string) (int64, error) {
	key := "token:" + token

	val, err := r.client.Get(ctx, key).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, errors.New("token not found")
		}

		return 0, fmt.Errorf("failed to get chat ID: %w", err)
	}

	return val, nil
}

// DeleteToken deletes the chat ID associated with a specific token.
func (r *RedisRepository) DeleteToken(ctx context.Context, token string) error {
	key := "token:" + token

	err := r.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}

	return nil
}

// SaveUserServices saves the chat ID associated with a specific token.
func (r *RedisRepository) SaveUserServices(ctx context.Context, chatID int64, services []string) error {
	oldServices, _ := r.GetUserServices(ctx, chatID)

	for _, svc := range oldServices {
		err := r.RemoveServiceSubscriber(ctx, svc, chatID)
		if err != nil {
			return fmt.Errorf("failed to remove service subscriber: %w", err)
		}
	}

	err := r.ClearUserServices(ctx, chatID)
	if err != nil {
		return fmt.Errorf("failed to clear user services: %w", err)
	}

	for _, service := range services {
		key := NormalizeServiceKey(service)

		err := r.AddUserService(ctx, chatID, key)
		if err != nil {
			return fmt.Errorf("failed to add user service: %w", err)
		}

		err = r.AddServiceSubscriber(ctx, key, chatID)
		if err != nil {
			return fmt.Errorf("failed to add service subscriber: %w", err)
		}
	}

	return nil
}

// DeleteUserServices deletes the chat ID associated with a specific token.
func (r *RedisRepository) DeleteUserServices(ctx context.Context, chatID int64) error {
	key := fmt.Sprintf("user_services:%d", chatID)

	err := r.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete user services: %w", err)
	}

	return nil
}

// GetAllTokens returns a map of tokens to their chat IDs.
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

// GetAllUsersWithServices returns a map of chat IDs to their subscribed services.
func (r *RedisRepository) GetAllUsersWithServices(ctx context.Context) (map[int64][]string, error) {
	pattern := "user_services:*"

	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user services keys: %w", err)
	}

	result := make(map[int64][]string)

	for _, key := range keys {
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

// Close closes Redis client.
func (r *RedisRepository) Close() error {
	err := r.client.Close()
	if err != nil {
		return fmt.Errorf("failed to close Redis client: %w", err)
	}

	return nil
}

// SaveUserIDMapping saves mapping between user ID and chat ID.
func (r *RedisRepository) SaveUserIDMapping(ctx context.Context, userID string, chatID int64) error {
	key := "user_id:" + userID

	err := r.client.Set(ctx, key, chatID, r.ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to save user ID mapping: %w", err)
	}

	return nil
}

// GetChatIDByUserID returns chat ID by user ID.
func (r *RedisRepository) GetChatIDByUserID(ctx context.Context, userID int64) (int64, error) {
	key := fmt.Sprintf("user_id:%d", userID)

	val, err := r.client.Get(ctx, key).Int64()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, errors.New("user_id not found")
		}

		return 0, fmt.Errorf("failed to get chat ID by user_id: %w", err)
	}

	return val, nil
}

// NormalizeServiceKey normalizes service URL to be used as a Redis key.
func NormalizeServiceKey(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return strings.ToLower(strings.TrimRight(raw, "/"))
	}

	return strings.ToLower(
		strings.TrimRight(u.Host+u.Path, "/"),
	)
}
