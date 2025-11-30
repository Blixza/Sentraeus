package service

import "gitlab.crja72.ru/11-go/sentraeus/internal/model"

type CreateUserDTO struct {
	Email    string
	Password string
}

type UserService interface {
	CreateUser(user CreateUserDTO) (string, error)
	FindUserByID(id string) (model.User, error)
	FindUserByEmail(email string) (model.User, error)
}
