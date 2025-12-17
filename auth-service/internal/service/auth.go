// Package service provides services.
package service

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrWrongPassword is returned when a user provides an incorrect password.
	ErrWrongPassword = errors.New("wrong password")
)

// JWTExpiration defines the expiration duration for JWT tokens.
const JWTExpiration = time.Minute * 15

// RegisterUserPayload represents the data required to register a new user.
type RegisterUserPayload struct {
	Email    string
	Password string
}

// LoginUserPayload represents the data required to log in a user.
type LoginUserPayload struct {
	Email    string
	Password string
}

// AuthService defines the interface for authentication-related operations.
type AuthService interface {
	RegisterUser(ctx context.Context, user RegisterUserPayload) (string, error)
	LoginUser(ctx context.Context, user LoginUserPayload) (string, error)

	CreateJWTToken(ctx context.Context, userID uuid.UUID) (string, error)
	GetBotToken(ctx context.Context, userID uuid.UUID) (string, error)
}

// AuthServiceImpl is the implementation of AuthService.
type AuthServiceImpl struct {
	userService    UserService
	sessionService SessionService
	privateKey     *rsa.PrivateKey
}

// NewAuthService creates a new instance of AuthService.
func NewAuthService(userService UserService, sessionService SessionService, privateKey string) *AuthServiceImpl {
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(privateKey))
	if err != nil {
		panic(err)
	}

	return &AuthServiceImpl{
		userService:    userService,
		sessionService: sessionService,
		privateKey:     key,
	}
}

// RegisterUser registers a new user and creates a session for them.
func (s *AuthServiceImpl) RegisterUser(ctx context.Context, user RegisterUserPayload) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password AuthServiceImpl.RegisterUser: %w", err)
	}

	userID, err := s.userService.CreateUser(ctx, CreateUserPayload{
		Email:    user.Email,
		Password: string(hashedPassword),
	})
	if err != nil {
		return "", fmt.Errorf("failed to create user AuthServiceImpl.RegisterUser: %w", err)
	}

	token, err := s.sessionService.CreateSession(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to create session AuthServiceImpl.RegisterUser: %w", err)
	}

	return token, nil
}

// LoginUser authenticates a user and creates a new session.
func (s *AuthServiceImpl) LoginUser(ctx context.Context, user LoginUserPayload) (string, error) {
	foundUser, err := s.userService.FindUserByEmail(ctx, user.Email)
	if err != nil {
		return "", fmt.Errorf("failed to find user AuthServiceImpl.LoginUser: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(foundUser.HashedPassword), []byte(user.Password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", ErrWrongPassword
		}

		return "", fmt.Errorf("failed to compare password AuthServiceImpl.LoginUser: %w", err)
	}

	token, err := s.sessionService.CreateSession(ctx, foundUser.ID)
	if err != nil {
		return "", fmt.Errorf("failed to create session AuthServiceImpl.LoginUser: %w", err)
	}

	return token, nil
}

// CreateJWTToken creates a JWT token for the given user ID.
func (s *AuthServiceImpl) CreateJWTToken(ctx context.Context, userID uuid.UUID) (string, error) {
	user, err := s.userService.FindUserByID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to find user AuthServiceImpl.CreateJWTToken: %w", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(JWTExpiration).Unix(),
		"iat":     time.Now().Unix(),
		"iss":     "sentraeus",
		"sub":     "sentraeus",
	})

	tokenString, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to create JWT token AuthServiceImpl.CreateJWTToken: %w", err)
	}

	return tokenString, nil
}

func (s *AuthServiceImpl) GetBotToken(ctx context.Context, userID uuid.UUID) (string, error) {
	user, err := s.userService.FindUserByID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to find user AuthServiceImpl.GetBotToken: %w", err)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"user_id": user.ID,
		"iss":     "sentraeus",
		"sub":     "bot",
		"aud":     "bot",
		"iat":     time.Now().Unix(),
		"jti":     uuid.New().String(),
		"typ":     "api",
	})

	tokenString, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to create JWT token AuthServiceImpl.GetBotToken: %w", err)
	}

	return tokenString, nil
}
