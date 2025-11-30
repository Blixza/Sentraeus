package statushistory

import (
	"time"

	"github.com/google/uuid"
)

type ServiceStatusHistoryRepository interface {
	Create(s *ServiceStatusHistory) error
	ListByService(serviceID uuid.UUID, since time.Time) ([]*ServiceStatusHistory, error)
}