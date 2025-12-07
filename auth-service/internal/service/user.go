package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/auth-service/internal/repository"
)

var (
	// ErrUserNotFound is returned when a user is not found in the repository.
	ErrUserNotFound = errors.New("user not found")
)

// CreateUserPayload represents the data required to create a new user.
type CreateUserPayload struct {
	Email    string
	Password string
}

// UserService defines the interface for user-related operations.
//
//go:generate mockgen -source user.go -destination=mocks/user.go -package=mockservice
type UserService interface {
	CreateUser(ctx context.Context, user CreateUserPayload) (uuid.UUID, error)
	FindUserByID(ctx context.Context, id uuid.UUID) (model.User, error)
	FindUserByEmail(ctx context.Context, email string) (model.User, error)
}

// UserServiceImpl is the implementation of UserService.
type UserServiceImpl struct {
	userRepo repository.UserRepository
}

// NewUserService creates a new instance of UserService.
func NewUserService(userRepo repository.UserRepository) *UserServiceImpl {
	return &UserServiceImpl{userRepo: userRepo}
}

// CreateUser creates a new user and returns its ID.
func (u *UserServiceImpl) CreateUser(ctx context.Context, user CreateUserPayload) (uuid.UUID, error) {
	id, err := u.userRepo.CreateUser(ctx, repository.CreateUserPayload{
		Email:          user.Email,
		HashedPassword: user.Password,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create user: %w", err)
	}

	return id, nil
}

// FindUserByEmail retrieves a user by their email.
// Returns ErrUserNotFound if the user does not exist.
func (u *UserServiceImpl) FindUserByEmail(ctx context.Context, email string) (model.User, error) {
	user, err := u.userRepo.FindUserByEmail(ctx, email)
	if errors.Is(err, repository.ErrUserNotFound) {
		return model.User{}, ErrUserNotFound
	}

	if err != nil {
		return model.User{}, fmt.Errorf("failed to find user by email: %w", err)
	}

	return user, nil
}

// FindUserByID retrieves a user by their ID.
// Returns ErrUserNotFound if the user does not exist.
func (u *UserServiceImpl) FindUserByID(ctx context.Context, id uuid.UUID) (model.User, error) {
	user, err := u.userRepo.FindUserByID(ctx, id)
	if errors.Is(err, repository.ErrUserNotFound) {
		return model.User{}, ErrUserNotFound
	}

	if err != nil {
		return model.User{}, fmt.Errorf("failed to find user by id: %w", err)
	}

	return user, nil
}
