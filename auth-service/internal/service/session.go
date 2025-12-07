package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/repository"
)

const (
	// DefaultSessionDuration defines the default duration for a session.
	DefaultSessionDuration = 24 * time.Hour * 30
	// HalfSessionDuration is half of the default session duration.
	HalfSessionDuration = DefaultSessionDuration / 2
)

// KeySize is the size of the session token in bytes.
// Good entropy balance for security and usability.
const KeySize = 16

var (
	// ErrSessionNotFound is returned when a session is not found in the repository.
	ErrSessionNotFound = errors.New("session not found")
)

// GenerateSecureRandomString generates a secure random string of the specified byte length.
// The returned string is hex-encoded.
func GenerateSecureRandomString(byteLength int) (string, error) {
	b := make([]byte, byteLength)

	_, err := rand.Read(b)
	if err != nil {
		return "", fmt.Errorf("failed to generate secure random string: %w", err)
	}

	return hex.EncodeToString(b), nil
}

// SessionService defines the interface for session-related operations.
//
//go:generate mockgen -source session.go -destination=mocks/session.go -package=mockservice
type SessionService interface {
	CreateSession(ctx context.Context, userID uuid.UUID) (string, error)
	DestroySession(ctx context.Context, sessionID uuid.UUID) error
	ExtendSession(ctx context.Context, sessionID uuid.UUID) error
	GetSessionByToken(ctx context.Context, token string) (model.Session, error)
	GetSessionByID(ctx context.Context, sessionID uuid.UUID) (model.Session, error)
}

// SessionServiceImpl is the implementation of SessionService.
type SessionServiceImpl struct {
	sessionRepo repository.SessionRepository
}

// NewSessionService creates a new instance of SessionService.
func NewSessionService(sessionRepo repository.SessionRepository) *SessionServiceImpl {
	return &SessionServiceImpl{sessionRepo: sessionRepo}
}

// CreateSession creates a new session for the given user ID and returns the session token.
func (s SessionServiceImpl) CreateSession(ctx context.Context, userID uuid.UUID) (string, error) {
	token, err := GenerateSecureRandomString(KeySize)
	if err != nil {
		return "", fmt.Errorf("failed to generated session token SessionServiceImpl.CreateSession: %w", err)
	}

	hashedToken := sha256.Sum256([]byte(token))

	_, err = s.sessionRepo.CreateSession(ctx,
		//nolint:exhaustruct
		model.Session{
			UserID:      userID,
			HashedToken: hex.EncodeToString(hashedToken[:]),
		},
	)
	if err != nil {
		return "", fmt.Errorf("failed to create session SessionServiceImpl.CreateSession: %w", err)
	}

	return token, nil
}

// DestroySession deletes a session by its ID.
func (s SessionServiceImpl) DestroySession(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionRepo.DeleteSession(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("failed to delete session SessionServiceImpl.DestroySession: %w", err)
	}

	return nil
}

// ExtendSession extends the expiration time of a session.
// Typically called when a user is active to keep their session alive.
func (s SessionServiceImpl) ExtendSession(ctx context.Context, sessionID uuid.UUID) error {
	err := s.sessionRepo.ExtendSession(ctx, sessionID, time.Now().Add(HalfSessionDuration))
	if err != nil {
		return fmt.Errorf("failed to extend session SessionServiceImpl.ExtendSession: %w", err)
	}

	return nil
}

// GetSessionByToken retrieves a session by its token.
// Returns ErrSessionNotFound if the session does not exist.
func (s SessionServiceImpl) GetSessionByToken(ctx context.Context, token string) (model.Session, error) {
	hashedToken := sha256.Sum256([]byte(token))
	token = hex.EncodeToString(hashedToken[:])

	session, err := s.sessionRepo.GetSessionByToken(ctx, token)

	if errors.Is(err, repository.ErrSessionNotFound) {
		return model.Session{}, ErrSessionNotFound
	}

	if err != nil {
		return model.Session{}, fmt.Errorf("failed to get session by token SessionServiceImpl.GetSessionByToken: %w", err)
	}

	return session, nil
}

// GetSessionByID retrieves a session by its ID.
// Returns ErrSessionNotFound if the session does not exist.
func (s SessionServiceImpl) GetSessionByID(ctx context.Context, sessionID uuid.UUID) (model.Session, error) {
	session, err := s.sessionRepo.GetSessionByID(ctx, sessionID)

	if errors.Is(err, repository.ErrSessionNotFound) {
		return model.Session{}, ErrSessionNotFound
	}

	if err != nil {
		return model.Session{}, fmt.Errorf("failed to get session by ID SessionServiceImpl.GetSessionByID: %w", err)
	}

	return session, nil
}
