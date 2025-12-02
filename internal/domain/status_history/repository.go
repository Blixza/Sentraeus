package statushistory

import (
	"github.com/google/uuid"
)

type ServiceStatusHistoryRepository interface {
	Create(s *ServiceStatusHistory) error
	LastByServiceID(serviceID uuid.UUID) (*ServiceStatusHistory, error)
	ListByServiceID(serviceID uuid.UUID) ([]*ServiceStatusHistory, error)
}