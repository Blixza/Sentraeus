package statushistory

import (
	"context"

	"github.com/google/uuid"
)

// Repository defines the interface for data access operations related to
// ServiceStatusHistory entities.
//
//go:generate mockgen -source=repository.go -destination=../../../test/mocks/status_history/history_repo.go -package=mock_statushistory
type Repository interface {
	// Create persists a new ServiceStatusHistory record.
	Create(ctx context.Context, s *ServiceStatusHistory) error

	// LastByServiceID retrieves the most recent ServiceStatusHistory record
	// for a given Service ID.
	LastByServiceID(ctx context.Context, serviceID uuid.UUID) (*ServiceStatusHistory, error)

	// ListByServiceID retrieves all ServiceStatusHistory records
	// associated with a given Service ID.
	ListByServiceID(ctx context.Context, serviceID uuid.UUID) ([]*ServiceStatusHistory, error)

	// GetLastStatus retrieves last status of service.
	GetLastStatus(ctx context.Context, serviceID uuid.UUID) (Status, error)
}
