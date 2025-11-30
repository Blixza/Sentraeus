package statushistory

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusUp Status = "UP"
	StatusDown Status = "DOWN"
	StatusTimeout Status = "TIMEOUT"
	StatusError Status = "ERROR"
)

type ServiceStatusHistory struct {
	ID uuid.UUID
	ServiceId uuid.UUID
	Status Status
	ResponseTime int
	HTTPStatus int
	CheckedAt time.Time
}