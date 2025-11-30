package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type CreateUserPayload struct {
	Email    string
	Password string
}

type UserService interface {
	CreateUser(ctx context.Context, user CreateUserPayload) (uuid.UUID, error)
	FindUserByID(ctx context.Context, id uuid.UUID) (model.User, error)
	FindUserByEmail(ctx context.Context, email string) (model.User, error)
}
