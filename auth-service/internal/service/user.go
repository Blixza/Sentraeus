package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gitlab.crja72.ru/11-go/sentraeus/internal/model"
	"gitlab.crja72.ru/11-go/sentraeus/internal/repository"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

type CreateUserPayload struct {
	Email    string
	Password string
}

//go:generate mockgen -source user.go -destination=mocks/user.go -package=mockservice
type UserService interface {
	CreateUser(ctx context.Context, user CreateUserPayload) (uuid.UUID, error)
	FindUserByID(ctx context.Context, id uuid.UUID) (model.User, error)
	FindUserByEmail(ctx context.Context, email string) (model.User, error)
}

type UserServiceImpl struct {
	userRepo repository.UserRepository
}

func (u *UserServiceImpl) CreateUser(ctx context.Context, user CreateUserPayload) (uuid.UUID, error) {
	return u.userRepo.CreateUser(ctx, repository.CreateUserPayload{
		Email:          user.Email,
		HashedPassword: user.Password,
	})
}

func (u *UserServiceImpl) FindUserByEmail(ctx context.Context, email string) (model.User, error) {
	return u.userRepo.FindUserByEmail(ctx, email)
}

func (u *UserServiceImpl) FindUserByID(ctx context.Context, id uuid.UUID) (model.User, error) {
	return u.userRepo.FindUserByID(ctx, id)
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &UserServiceImpl{userRepo: userRepo}
}
