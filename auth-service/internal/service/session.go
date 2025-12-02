package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/internal/repository"
)

const (
	DefaultSessionDuration = 24 * time.Hour * 30
	HalfSessionDuration    = DefaultSessionDuration / 2
)

func GenerateSecureRandomString(byteLength int) (string, error) {
	b := make([]byte, byteLength)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

//go:generate mockgen -source session.go -destination=mocks/session.go -package=mockservice
type SessionService interface {
	CreateSession(ctx context.Context, userID uuid.UUID) (string, error)
	DestroySession(ctx context.Context, sessionID uuid.UUID) error
	ExtendSession(ctx context.Context, sessionID uuid.UUID) error
	GetSessionByToken(ctx context.Context, token string) (model.Session, error)
}

type SessionServiceImpl struct {
	sessionRepo repository.SessionRepository
}

func (s SessionServiceImpl) CreateSession(ctx context.Context, userID uuid.UUID) (string, error) {
	token, err := GenerateSecureRandomString(16)
	if err != nil {
		return "", fmt.Errorf("failed to generated session token SessionServiceImpl.CreateSession: %w", err)
	}

	hashedToken := sha256.Sum256([]byte(token))

	_, err = s.sessionRepo.CreateSession(ctx, model.Session{
		UserID:      userID,
		HashedToken: hex.EncodeToString(hashedToken[:]),
	})

	if err != nil {
		return "", fmt.Errorf("failed to create session SessionServiceImpl.CreateSession: %w", err)
	}

	return token, nil
}

func (s SessionServiceImpl) DestroySession(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionRepo.DeleteSession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to delete session SessionServiceImpl.DestroySession: %w", err)
	}

	return nil
}

func (s SessionServiceImpl) ExtendSession(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionRepo.ExtendSession(ctx, sessionID, time.Now().Add(HalfSessionDuration))
	if err != nil {
		return fmt.Errorf("failed to extend session SessionServiceImpl.ExtendSession: %w", err)
	}

	return nil
}

func (s SessionServiceImpl) GetSessionByToken(ctx context.Context, token string) (model.Session, error) {
	hashedToken := sha256.Sum256([]byte(token))
	token = hex.EncodeToString(hashedToken[:])

	return s.sessionRepo.GetSessionByToken(ctx, token)
}

func NewSessionService(sessionRepo repository.SessionRepository) SessionService {
	return &SessionServiceImpl{sessionRepo: sessionRepo}
}
