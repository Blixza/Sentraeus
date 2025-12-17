package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/model"
)

const (
	redisPrefix = "session:"
	redisTTL    = time.Minute * 10
)

func keyByID(id uuid.UUID) string {
	return redisPrefix + id.String()
}

// SessionServiceCached is a cached implementation of SessionService using Redis.
type SessionServiceCached struct {
	sessionService SessionService
	redis          *redis.Client
}

// NewSessionServiceCached creates a new instance of SessionServiceCached.
func NewSessionServiceCached(sessionService SessionService, redisClient *redis.Client) *SessionServiceCached {
	return &SessionServiceCached{
		sessionService: sessionService,
		redis:          redisClient,
	}
}

// CreateSession creates a new session in the underlying service and caches it.
func (s *SessionServiceCached) CreateSession(ctx context.Context, userID uuid.UUID) (string, error) {
	token, err := s.sessionService.CreateSession(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	session, err := s.sessionService.GetSessionByToken(ctx, token)
	if err == nil {
		raw, err := json.Marshal(session)
		if err == nil {
			_ = s.redis.Set(ctx, keyByID(session.ID), raw, redisTTL).Err()
		}
	}

	return token, nil
}

// DestroySession destroys the session in the underlying service and removes it from cache.
func (s *SessionServiceCached) DestroySession(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionService.DestroySession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to destroy session: %w", err)
	}

	_ = s.redis.Del(ctx, keyByID(sessionID)).Err()

	return nil
}

// ExtendSession extends the expiration time of a session.
func (s *SessionServiceCached) ExtendSession(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionService.ExtendSession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to extend session: %w", err)
	}

	_ = s.redis.Expire(ctx, keyByID(sessionID), redisTTL).Err()

	session, err := s.sessionService.GetSessionByID(ctx, sessionID)
	if err == nil {
		raw, err := json.Marshal(session)
		if err == nil {
			_ = s.redis.Set(ctx, keyByID(session.ID), raw, redisTTL).Err()
		}
	}

	return nil
}

// GetSessionByToken gets session from the underlying service and caches it.
func (s *SessionServiceCached) GetSessionByToken(ctx context.Context, token string) (model.Session, error) {
	session, err := s.sessionService.GetSessionByToken(ctx, token)
	if err != nil {
		return model.Session{}, fmt.Errorf("failed to get session by token: %w", err)
	}

	raw, err := json.Marshal(session)
	if err == nil {
		_ = s.redis.Set(ctx, keyByID(session.ID), raw, redisTTL).Err()
	}

	return session, nil
}

// GetSessionByID tries to get session from cache, if not found - gets it from the underlying service and caches it.
func (s *SessionServiceCached) GetSessionByID(ctx context.Context, sessionID uuid.UUID) (model.Session, error) {
	raw, err := s.redis.Get(ctx, keyByID(sessionID)).Result()
	if err == nil {
		var session model.Session

		err := json.Unmarshal([]byte(raw), &session)
		if err == nil {
			return session, nil
		}
	}

	session, err := s.sessionService.GetSessionByID(ctx, sessionID)
	if err != nil {
		return model.Session{}, fmt.Errorf("failed to get session by id: %w", err)
	}

	{
		raw, err := json.Marshal(session)
		if err == nil {
			_ = s.redis.Set(ctx, keyByID(sessionID), raw, redisTTL).Err()
		}
	}

	return session, nil
}
