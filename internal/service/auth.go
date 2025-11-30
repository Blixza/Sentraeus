package service

import "gitlab.crja72.ru/11-go/sentraeus/internal/model"

type AuthService interface {
	CreateSession(userID string) (string, error)
	FindSessionByID(id string) (model.Session, error)
	DeleteSession(id string) error
	ExtendSession(id string) error
}
