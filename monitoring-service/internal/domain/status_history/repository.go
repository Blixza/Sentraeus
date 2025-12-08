package statushistory

import (
	"github.com/google/uuid"
)

// Repository defines the interface for data access operations related to
// ServiceStatusHistory entities.
type Repository interface {
	// Create persists a new ServiceStatusHistory record.
	Create(s *ServiceStatusHistory) error

	// LastByServiceID retrieves the most recent ServiceStatusHistory record 
	// for a given Service ID.
	LastByServiceID(serviceID uuid.UUID) (*ServiceStatusHistory, error)

	// ListByServiceID retrieves all ServiceStatusHistory records 
	// associated with a given Service ID.
	ListByServiceID(serviceID uuid.UUID) ([]*ServiceStatusHistory, error)

	// GetLastStatus retrieves last status of service.
	GetLastStatus(serviceID uuid.UUID) (Status, error)
}
