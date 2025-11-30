package service

import "github.com/google/uuid"

type Service struct {
	ID uuid.UUID
	ProjectID uuid.UUID
	Name string
	Url string
	Method string
	ExpectedStatus int
	Interval int
	RetryCount int
	Timeout int
	Active bool
}