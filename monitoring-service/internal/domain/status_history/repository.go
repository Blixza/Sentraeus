package statushistory

import (
	"github.com/google/uuid"
)

// ServiceStatusHistoryRepository defines the interface for the service status history repository.
type ServiceStatusHistoryRepository interface {
	Create(s *ServiceStatusHistory) error
	LastByServiceID(serviceID uuid.UUID) (*ServiceStatusHistory, error)
	ListByServiceID(serviceID uuid.UUID) ([]*ServiceStatusHistory, error)
}
